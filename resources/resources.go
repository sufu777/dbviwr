package resources

import (
	_ "embed"

	"github.com/egoist/mygo/ui"
)

//go:embed icon/unplug.svg
var unplugIcon []byte

//go:embed icon/database-search.svg
var databaseSearch []byte

var circleCheck []byte

//go:embed icon/circle-x.svg
var circleX []byte

var UnplugIconSvg *ui.SVG
var DatabaseSearchSvg *ui.SVG
var CircleCheckSVg *ui.SVG
var CircleXSVg *ui.SVG

func init() {
	UnplugIconSvg, _ = ui.ParseSVG(unplugIcon)
	DatabaseSearchSvg, _ = ui.ParseSVG(databaseSearch)
	CircleCheckSVg, _ = ui.ParseSVG(circleCheck)
	CircleXSVg, _ = ui.ParseSVG(circleX)
}
