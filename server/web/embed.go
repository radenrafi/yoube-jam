// Package web embeds the built frontend (written here by `npm run build`).
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

// BuildID names the embedded frontend build: a short hash of its index.html,
// which changes with every bundle because Vite puts content hashes in the asset
// names. "" when no frontend was built. Clients compare it across reconnects to
// notice that the page they run is older than the server.
func BuildID() string {
	return buildID(FS())
}

func buildID(fsys fs.FS) string {
	b, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:6])
}
