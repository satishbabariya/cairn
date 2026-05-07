// Package build exposes the compiled web assets to the rest of cairn.
//
// The build/dist directory is populated by `cd web && npm run build` (or
// `make web-build`). It is gitignored; release pipelines must run the web
// build before `go build`.
package build

import "embed"

//go:embed all:dist
var assets embed.FS

// Assets returns an embed.FS rooted at the web build output ("dist/").
func Assets() embed.FS { return assets }
