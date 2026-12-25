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
	Name        *ui.Signal[string]
	Host        *ui.Signal[string]
	Port        *ui.Signal[float64]
	Username    *ui.Signal[string]
	TenantName  *ui.Signal[string]
	ClusterName *ui.Signal[string]
	Password    *ui.Signal[string]
}

func NewAddConnPage() *AddConnPage {
	return &AddConnPage{
		Name:        ui.NewSignal(""),
		Host:        ui.NewSignal(""),
		Port:        ui.NewSignal(3306.0),
		Username:    ui.NewSignal(""),
		TenantName:  ui.NewSignal(""),
		ClusterName: ui.NewSignal(""),
		Password:    ui.NewSignal(""),
	}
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
	ui.Form(func() {
		ui.Field("连接名称:", func() {
			ui.TextInput(a.Name)
		})
		ui.Field("主机:", func() {
			ui.TextInput(a.Host)
		})
		ui.Field("端口:", func() {
			ui.NumberInput(a.Port, 0, 65535, 1)
		})
		ui.Field("用户名:", func() {
			ui.TextInput(a.Username)
		})
		ui.Field("租户:", func() {
			ui.TextInput(a.TenantName)
		})
		ui.Field("集群:", func() {
			ui.TextInput(a.ClusterName)
		})
		ui.Field("密码:", func() {
			ui.TextInput(a.Password).Password(true)
		})
	}).Style(s.Width(400), s.PaddingTop(10))
}

func (a *AddConnPage) Security() {
	ui.Text("cccc")
}
