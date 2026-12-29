package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lonewolfyx/devkit/packages/port/internal/ports"
	native "github.com/lonewolfyx/devkit/packages/port/modules/ports"
)

func main() {
	mygo.App.SetName("Port")
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.WhenReady(func() {
		view, err := native.NewManager()
		if err != nil {
			log.Fatal("无法载入端口管理器：", err)
		}
		view.Connect(&ports.Service{})
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "Port · 端口管理", Width: 920, Height: 640, MinWidth: 760, MinHeight: 480,
			StateKey: "manager",
			Content: ui.View(func() {
				ui.NativeView(view).Style(s.Width(s.Fill), s.Height(s.Fill))
			}),
		})
		show := func() {
			if window.IsMinimized() {
				window.Restore()
			}
			window.Show()
			window.Focus()
		}
		mygo.App.OnSecondInstance(func([]string, string) { show() })
		mygo.App.OnActivate(func(visible bool) {
			if !visible {
				show()
			}
		})
		mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
			{Label: "Port", Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleAbout, Label: "关于 Port"}, mygo.Separator(),
				{Role: mygo.RoleHide, Label: "隐藏 Port"}, {Role: mygo.RoleHideOthers, Label: "隐藏其他"},
				{Role: mygo.RoleUnhide, Label: "显示全部"}, mygo.Separator(),
				{Role: mygo.RoleQuit, Label: "退出 Port"},
			}},
			{Label: "文件", Submenu: []*mygo.MenuItem{{Role: mygo.RoleClose, Label: "关闭窗口"}}},
			{Role: mygo.RoleEditMenu, Label: "编辑"},
			{Label: "显示", Submenu: []*mygo.MenuItem{
				{Label: "搜索", Accelerator: "Cmd+F", Click: func(*mygo.MenuItem, *mygo.Window) {
					show()
					view.FocusSearch()
				}},
				{Label: "刷新端口", Accelerator: "Cmd+R", Click: func(*mygo.MenuItem, *mygo.Window) {
					show()
					view.Refresh()
				}},
				mygo.Separator(), {Role: mygo.RoleToggleFullScreen, Label: "切换全屏幕"},
			}},
			{Role: mygo.RoleWindowMenu, Label: "窗口"},
		}))
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
