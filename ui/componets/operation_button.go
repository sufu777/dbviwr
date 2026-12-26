package componets

import (
	"github.com/egoist/mygo/plugins/loading"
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

func LoadingButton(label string, isLoading *ui.Signal[bool]) ui.Element {
	return ui.Button("").Label(label).Disabled(isLoading).Children(func() {
		ui.Show(isLoading, func() {
			loading.Arc()
			ui.Text(label)
		}, func() {
			ui.Text(label)
		})
	})
}
