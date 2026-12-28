package icons

import (
	"embed"
	_ "embed"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/*.svg
var files embed.FS

func load(name string) *ui.SVG {
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic("icons: " + err.Error())
	}
	return ui.MustParseSVG(data)
}

var (
	Folders = load("folders")
	Setting = load("setting")
	Search  = load("search")
)
