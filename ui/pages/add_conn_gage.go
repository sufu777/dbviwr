package pages

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var emptyFunc = func() {}

type ConnectionDefinition struct {
}

type AddConnPage struct {
}

func (a *AddConnPage) View() {
	c := ui.Current()
	bar := c.TitleBar()
	currentTab := ui.NewSignal(0)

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
			ui.Text("添加连接").Style(s.FontWeight(s.Bold))
		})
		ui.Row().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Justify(s.Center), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Tabs(currentTab, "连接", "安全")
				ui.TabPanels(currentTab, a.AddConnPanel, a.Security)
			})
		})
		ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
			window := mygo.CurrentWindow()
			ui.Button("取消").OnClick(func() {
				window.Close()
			})
			ui.PrimaryButton("确认").OnClick(func() {

			})
		})
	})

}

func (a *AddConnPage) AddConnPanel() {
	ui.Text("asdasd")
}

func (a *AddConnPage) Security() {
	ui.Text("cccc")
}
