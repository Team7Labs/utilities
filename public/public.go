// Package public embeds the public directory, including the Vite build in public/build, so the
// application deploys as a single binary. Run npm run build before go build.
package public

import "embed"

//go:embed all:*
var Files embed.FS
