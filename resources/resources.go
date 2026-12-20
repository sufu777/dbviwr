package resources

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

//go:embed icon/unplug.svg
var unplugIcon []byte

//go:embed icon/database-search.svg
var databaseSearch []byte

var UnplugIconSvg *ui.SVG
var DatabaseSearchSvg *ui.SVG

func init() {
	UnplugIconSvg, _ = ui.ParseSVG(unplugIcon)
	DatabaseSearchSvg, _ = ui.ParseSVG(databaseSearch)
}
