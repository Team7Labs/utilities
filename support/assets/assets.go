// Package assets serves the public files embedded in the binary and renders the tags that load the
// embedded Vite build, so production needs no public directory on disk. While the Vite development
// server runs, pages load assets from it instead.
package assets

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"

	"go.laravel.com/vite"
	"go.laravel.com/web"
)

// manifestPaths are where Vite writes its manifest, depending on the plugin version.
var manifestPaths = []string{"build/.vite/manifest.json", "build/manifest.json"}

// Embedded holds the files of an embedded public directory.
type Embedded struct {
	files    map[string]file
	manifest map[string]chunk
	version  string
}

type file struct {
	data        []byte
	contentType string
	etag        string
	immutable   bool
}

type chunk struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

// Load reads every file of public into memory. A public directory without a Vite build loads, so
// tests and type checks run before npm run build.
func Load(public fs.FS) (*Embedded, error) {
	e := &Embedded{files: map[string]file{}}

	err := fs.WalkDir(public, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !isServable(name) {
			return err
		}

		data, err := fs.ReadFile(public, name)
		if err != nil {
			return err
		}

		sum := sha256.Sum256(data)
		e.files["/"+name] = file{
			data:        data,
			contentType: cmp.Or(mime.TypeByExtension(path.Ext(name)), "application/octet-stream"),
			etag:        `"` + hex.EncodeToString(sum[:8]) + `"`,
			immutable:   strings.HasPrefix(name, "build/assets/"),
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, name := range manifestPaths {
		raw, err := fs.ReadFile(public, name)
		if err != nil {
			continue
		}
		if err := json.Unmarshal(raw, &e.manifest); err != nil {
			return nil, fmt.Errorf("assets: %s isn't a Vite manifest: %w", name, err)
		}

		sum := sha256.Sum256(raw)
		e.version = hex.EncodeToString(sum[:8])

		break
	}

	return e, nil
}

// Version identifies the embedded build, so Inertia reloads pages that were loaded with an older one.
func (e *Embedded) Version(*web.Request) string {
	return e.version
}

// Has reports whether name, such as "/favicon.ico", is served from the binary.
func (e *Embedded) Has(name string) bool {
	_, ok := e.files[name]

	return ok
}

// Handle answers GET and HEAD requests for embedded files before routing.
func (e *Embedded) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return next(r)
	}

	f, ok := e.files[r.URL.Path]
	if !ok {
		return next(r)
	}

	cacheControl := "no-cache"
	if f.immutable {
		cacheControl = "public, max-age=31536000, immutable"
	}

	if r.Header.Get("If-None-Match") == f.etag {
		return web.NoContent().
			WithStatus(http.StatusNotModified).
			WithHeader("ETag", f.etag).
			WithHeader("Cache-Control", cacheControl)
	}

	return web.Stream(func(w io.Writer) error {
		if r.Method == http.MethodHead {
			return nil
		}
		_, err := w.Write(f.data)

		return err
	}).
		WithHeader("Content-Type", f.contentType).
		WithHeader("ETag", f.etag).
		WithHeader("Cache-Control", cacheControl)
}

// ViewFuncs adds the assets view function, which loads Vite entry points such as
// "resources/js/app.tsx" with their stylesheets and preloads.
func (e *Embedded) ViewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"assets": func(entries ...string) (template.HTML, error) {
			if _, hot := vite.From(ctx).HotURL(); hot {
				return vite.From(ctx).Tags(ctx, entries...)
			}

			return e.Tags(entries...)
		},
	}
}

// Tags returns the tags that load entries from the embedded build, or none when there is no build.
func (e *Embedded) Tags(entries ...string) (template.HTML, error) {
	if e.manifest == nil {
		return "", nil
	}

	var stylesheets, preloads, scripts []string
	for _, entry := range entries {
		c, ok := e.manifest[entry]
		if !ok {
			return "", fmt.Errorf("assets: %s isn't in the embedded Vite manifest: run npm run build, then go build", entry)
		}

		e.collect(entry, map[string]bool{}, &stylesheets, &preloads)
		if strings.HasSuffix(c.File, ".css") {
			stylesheets = appendUnique(stylesheets, c.File)
		} else {
			scripts = appendUnique(scripts, c.File)
		}
	}

	var tags []string
	for _, f := range stylesheets {
		tags = append(tags, `<link rel="stylesheet" href="`+url(f)+`">`)
	}
	for _, f := range preloads {
		if !slices.Contains(scripts, f) {
			tags = append(tags, `<link rel="modulepreload" href="`+url(f)+`">`)
		}
	}
	for _, f := range scripts {
		tags = append(tags, `<script type="module" src="`+url(f)+`"></script>`)
	}

	return template.HTML(strings.Join(tags, "\n")), nil
}

// collect gathers the stylesheets and modules a chunk imports, imported stylesheets first at every
// depth so a chunk's own styles win the cascade.
func (e *Embedded) collect(key string, visited map[string]bool, stylesheets, preloads *[]string) {
	if visited[key] {
		return
	}
	visited[key] = true

	c, ok := e.manifest[key]
	if !ok {
		return
	}
	for _, imported := range c.Imports {
		if dependency, ok := e.manifest[imported]; ok {
			*preloads = appendUnique(*preloads, dependency.File)
		}
		e.collect(imported, visited, stylesheets, preloads)
	}
	for _, css := range c.CSS {
		*stylesheets = appendUnique(*stylesheets, css)
	}
}

// isServable skips the Go source of the embedding package, the dev server's hot file, and the
// manifest, which only the server reads.
func isServable(name string) bool {
	return !strings.HasSuffix(name, ".go") && name != "hot" && !slices.Contains(manifestPaths, name)
}

func url(file string) string {
	return html.EscapeString("/build/" + file)
}

func appendUnique(list []string, value string) []string {
	if slices.Contains(list, value) {
		return list
	}

	return append(list, value)
}
