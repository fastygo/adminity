// Command tasks runs the Project & Task Manager app on fastygo/core/appkit.
package main

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	"github.com/fastygo/core/appkit"

	"github.com/fastygo/adminity/internal/modules/tasks"
)

//go:embed all:dist
var dist embed.FS

func main() {
	ui, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	laravel.Run(appkit.Options(tasks.Config(ui)))
}
