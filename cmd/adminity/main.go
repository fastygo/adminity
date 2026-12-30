// Command adminity runs the Adminity panel as one binary with the UI embedded.
package main

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	"github.com/fastygo/adminity/internal/app"
)

//go:embed all:dist
var dist embed.FS

func main() {
	ui, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	laravel.Run(app.Options(ui))
}
