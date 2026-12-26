package pages

import (
	"dbviwr/resources"
	"dbviwr/sql"
	"dbviwr/ui/componets"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	_ "github.com/go-sql-driver/mysql"
)

var emptyFunc = func() {}

// test成功状态的背景色
var successBgColor = s.RGB(218, 250, 219)

// test成功状态的前景色
var successFgColor = s.RGB(65, 214, 73)

// test 失败背景色
var failBgColor = s.RGB(254, 226, 231)

// test 失败前景色
var failFgColor = s.RGB(255, 0, 51)

type ConnectionDefinition struct {
}

type AddConnPage struct {
	Name           *ui.Signal[string]
	Host           *ui.Signal[string]
	Port           *ui.Signal[float64]
	Username       *ui.Signal[string]
	TenantName     *ui.Signal[string]
	ClusterName    *ui.Signal[string]
	Password       *ui.Signal[string]
	TestResultSucc *ui.Signal[bool]
	TestResultText *ui.Signal[string]

	ConnRsltTimer *time.Timer
}

func NewAddConnPage() *AddConnPage {
	return &AddConnPage{
		Name:           ui.NewSignal(""),
		Host:           ui.NewSignal("192.168.31.222"),
		Port:           ui.NewSignal(52881.0),
		Username:       ui.NewSignal("root"),
		TenantName:     ui.NewSignal(""),
		ClusterName:    ui.NewSignal(""),
		Password:       ui.NewSignal("123...qwe"),
		TestResultSucc: ui.NewSignal(true),
		TestResultText: ui.NewSignal(""),
	}
}

func (a *AddConnPage) View() {
	c := ui.Current()
	bar := c.TitleBar()
	currentTab := ui.NewSignal(0)
	testing := ui.NewSignal(false)

	ui.Column().Style(s.Height(s.Fill)).Children(func() {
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
		ui.Row().Style(s.Grow(1), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Justify(s.Center), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Tabs(currentTab, "连接", "安全")
				ui.TabPanels(currentTab, a.AddConnPanel, a.Security)
			})
		})
	})

	ui.Show(func() bool {
		return a.TestResultText.Get() != ""
	}, func() {
		ui.Show(a.TestResultSucc, func() {
			// 成功
			ui.Row().Style(s.Justify(s.Center), s.Align(s.Center), s.Background(successBgColor), s.Gap(8), s.Height(32)).Children(func() {
				ui.Icon(resources.CircleCheckSVg).Style(s.TextColor(successFgColor))
				ui.Text("连接成功").Style(s.TextColor(successFgColor))
				ui.Text(func() string {
					return "服务器版本" + a.TestResultText.Get()
				})
			})
		}, func() {
			ui.Text(func() string {
				return "连接失败：" + a.TestResultText.Get()
			})
		})
	})

	ui.Row().Style(s.PaddingBottom(8), s.PaddingRight(8), s.PaddingLeft(8), s.Justify(s.SpaceBetween)).Children(func() {
		componets.LoadingButton("测试连接", testing).OnClick(func() {
			testing.Set(true)
			var conn = &sql.ObConnProperty{
				Host:   a.Host.Get(),
				Port:   int(a.Port.Get()),
				User:   a.Username.Get(),
				Pass:   a.Password.Get(),
				DbName: "test",
			}
			go a.TestConnection(c, testing, conn)
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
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
		ui.Field("密码:", func() {
			ui.TextInput(a.Password).Password(true)
		})
	}).Style(s.Width(400), s.PaddingTop(10))
}

func (a *AddConnPage) Security() {
	ui.Text("cccc")
}

func (a *AddConnPage) TestConnection(c *ui.Context, sig *ui.Signal[bool], conn *sql.ObConnProperty) {
	version, err := sql.TestConnection(conn)
	if a.ConnRsltTimer == nil {
		a.ConnRsltTimer = time.NewTimer(2 * time.Second)
		defer a.ConnRsltTimer.Stop()
		go func() {
			if a.ConnRsltTimer != nil {
				a.ConnRsltTimer = time.NewTimer(2 * time.Second)
				defer a.ConnRsltTimer.Stop()
				defer func() {
					a.ConnRsltTimer = nil
				}()
			} else {
				a.ConnRsltTimer.Reset(2 * time.Second)
			}
			select {
			case <-a.ConnRsltTimer.C:
				c.Post(func() {
					a.TestResultText.Set("")
				})
			}
		}()
	} else {
		a.ConnRsltTimer.Reset(2 * time.Second)
	}

	c.Post(func() {
		sig.Set(false)
		if err != nil {
			a.TestResultSucc.Set(false)
			a.TestResultText.Set(err.Error())
		} else {
			a.TestResultSucc.Set(true)
			a.TestResultText.Set(version)
		}
	})
}
