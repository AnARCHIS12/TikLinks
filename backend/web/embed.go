// Package web embarque l'application Vue compilée (npm run build).
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// Dist retourne la racine de l'application compilée.
func Dist() (fs.FS, error) { return fs.Sub(files, "dist") }
