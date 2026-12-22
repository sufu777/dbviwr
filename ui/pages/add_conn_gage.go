package pages

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emptyFunc = func() {}

type ConnectionDefinition struct {
}

type AddConnCallback func() ConnectionDefinition

type AddConnPage struct {
	callback AddConnCallback
}

func (a *AddConnPage) View() {
	c := ui.Current()
	bar := c.TitleBar()

	ui.Column().Children(func() {
		// 设置双击事件为空函数来避免双击全屏
		ui.Row().DragWindow().OnWindowDoubleClick(emptyFunc).Style(s.Dynamic(func() s.Attr {
			b := bar.Get()
			return s.Of(
				s.Height(max(b.Height, 32)),
				s.Padding(0, b.Right+12, 0, b.Left+12),
				s.Justify(s.Center),
			)
		})).Children(func() {
			ui.Text("添加连接")
		})
		ui.Row().Style(s.Grow(1)).Children(func() {

		})
		ui.Spacer()
		ui.Row().Children(func() {
			window := mygo.CurrentWindow()
			ui.Button("取消").OnClick(func() {
				a.callback()
				window.Close()
			})
		})
	})

}
