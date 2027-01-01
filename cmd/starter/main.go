// Command starter is a minimal empty Adminity application built on fastygo/core/appkit
// with authentication, roles, settings, media, and backups, and zero business modules.
package main

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	"github.com/fastygo/core/appkit"
)

//go:embed all:dist
var dist embed.FS

func main() {
	ui, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	laravel.Run(appkit.Options(appkit.Config{
		AppName: "starter",
		Brand:   "Starter",
		Version: "0.1.0-dev",
		UI:      ui,
		Modules: nil,
	}))
}
