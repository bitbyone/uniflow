// Package web is the control plane's SPA, built into dist by `make web`
// and embedded in uniflow-server.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist is the built SPA; it holds no index.html until the web build ran.
func Dist() fs.FS {
	sub, _ := fs.Sub(dist, "dist")
	return sub
}
