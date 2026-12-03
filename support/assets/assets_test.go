package assets_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"app/support/assets"
)

var build = fstest.MapFS{
	"public.go":              {Data: []byte("package public")},
	"hot":                    {Data: []byte("http://localhost:5173")},
	"robots.txt":             {Data: []byte("User-agent: *")},
	"build/assets/app-1.js":  {Data: []byte("console.log(1)")},
	"build/assets/app-1.css": {Data: []byte("body{}")},
	"build/assets/page-2.js": {Data: []byte("export {}")},
	"build/assets/ui-3.js":   {Data: []byte("export {}")},
	"build/manifest.json": {Data: []byte(`{
		"resources/js/app.tsx": {"file": "assets/app-1.js", "css": ["assets/app-1.css"]},
		"resources/js/pages/home.tsx": {"file": "assets/page-2.js", "imports": ["_ui.js"]},
		"_ui.js": {"file": "assets/ui-3.js"}
	}`)},
}

func TestLoadingIndexesTheBuildAndSkipsPrivateFiles(t *testing.T) {
	embedded, err := assets.Load(build)
	if err != nil {
		t.Fatal(err)
	}

	for name, servable := range map[string]bool{
		"/robots.txt":            true,
		"/build/assets/app-1.js": true,
		"/public.go":             false,
		"/hot":                   false,
		"/build/manifest.json":   false,
	} {
		if got := embedded.Has(name); got != servable {
			t.Errorf("Has(%q) = %v, want %v", name, got, servable)
		}
	}

	if embedded.Version(nil) == "" {
		t.Error("the version is empty")
	}
}

func TestTagsLoadEntriesWithStylesheetsAndPreloads(t *testing.T) {
	embedded, err := assets.Load(build)
	if err != nil {
		t.Fatal(err)
	}

	tags, err := embedded.Tags("resources/js/app.tsx", "resources/js/pages/home.tsx")
	if err != nil {
		t.Fatal(err)
	}

	want := strings.Join([]string{
		`<link rel="stylesheet" href="/build/assets/app-1.css">`,
		`<link rel="modulepreload" href="/build/assets/ui-3.js">`,
		`<script type="module" src="/build/assets/app-1.js"></script>`,
		`<script type="module" src="/build/assets/page-2.js"></script>`,
	}, "\n")
	if string(tags) != want {
		t.Errorf("tags:\n%s\nwant:\n%s", tags, want)
	}

	if _, err := embedded.Tags("resources/js/missing.tsx"); err == nil {
		t.Error("expected an error for an entry missing from the manifest")
	}
}

func TestAPublicDirectoryWithoutABuildLoads(t *testing.T) {
	embedded, err := assets.Load(fstest.MapFS{"robots.txt": {Data: []byte("x")}})
	if err != nil {
		t.Fatal(err)
	}

	if tags, err := embedded.Tags("resources/js/app.tsx"); err != nil || tags != "" {
		t.Errorf("Tags = %q, %v; want no tags", tags, err)
	}
}
