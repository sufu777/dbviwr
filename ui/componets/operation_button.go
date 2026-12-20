package componets

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func OperationButton(label string, icon []byte) ui.Element {
	svg, err := ui.ParseSVG(icon)
	if err != nil {
		panic(err)
	}
	return ui.Button("").Label(label).Children(func() {
		ui.Icon(svg)
		ui.Text("Save").Style(s.NoWrap(true))
	})
}
