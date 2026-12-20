package pages

import (
	"dbviwr/resources"
	_ "embed"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page                 = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	operationButtonStyle = s.Of(s.BorderWidth(0), s.Radius(0))
)

type WorkSpace struct {
	// 侧边栏是否打开
	sideOpen *ui.Signal[bool]
}

func NewWorkSpace() *WorkSpace {
	return &WorkSpace{
		sideOpen: ui.NewSignal(false),
	}
}

// View 描述工作台页面布局
func (w *WorkSpace) View() {
	ui.Column().Style(page).Children(func() {
		// 第一行操作行，第一个按钮为
		ui.Row().Children(func() {
			ui.Button("").Style(operationButtonStyle).OnClick(w.OnNewConnection).Children(func() {
				ui.Icon(resources.UnplugIconSvg)
				ui.Text("新建链接")
			})
			ui.Button("").Style(operationButtonStyle).OnClick(func() {}).Children(func() {
				ui.Icon(resources.DatabaseSearchSvg)
				ui.Text("新建查询")
			})
		})
	})
}

func (w *WorkSpace) OnNewConnection() {
	println("新建链接")
}

func (w *WorkSpace) OnNewQuery() {
	println("新建查询")
}
