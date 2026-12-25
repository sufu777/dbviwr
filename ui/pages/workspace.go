package pages

import (
	"dbviwr/resources"
	_ "embed"

	"github.com/egoist/mygo"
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
			ui.Button("").Style(operationButtonStyle).OnClick(w.OnNewQuery).Children(func() {
				ui.Icon(resources.DatabaseSearchSvg)
				ui.Text("新建查询")
			})
		})
	})
}

func (w *WorkSpace) OnNewConnection() {
	window := mygo.CurrentWindow()
	connPage := NewAddConnPage()
	// 根据当前窗口大小以及位置计算子窗口，尽量居中
	w2, h2 := 800, 500
	w1, h1 := window.Size()
	x1, y1 := window.Position()
	x2 := (w1-w2)/2 + x1
	y2 := (h1-h2)/2 + y1
	mygo.NewWindow(mygo.WindowOptions{
		Title:             "新建连接",
		Parent:            window,
		Width:             w2,
		Height:            h2,
		Modal:             true,
		HideWindowButtons: true,
		DisableResize:     true,
		Position: &mygo.Point{
			X: x2,
			Y: y2,
		},
		TitleBarStyle: mygo.TitleBarHidden,
		Content:       ui.View(connPage.View),
	})
}

func (w *WorkSpace) OnNewQuery() {
	window := mygo.CurrentWindow()
	println(window.Size())
}
