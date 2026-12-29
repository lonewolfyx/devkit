package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lonewolfyx/devkit/internal/devkit"
	"github.com/lonewolfyx/devkit/modules/desktop"
)

func mustPath(id mygo.PathName) string {
	p, err := mygo.App.Path(id)
	if err != nil {
		log.Fatal(err)
	}
	return p
}

func main() {
	mygo.App.SetName("DevKit")
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	svc := devkit.New(mustPath(mygo.PathHome), mustPath(mygo.PathDownloads), mustPath(mygo.PathUserData))
	defer svc.Shutdown()
	mygo.App.WhenReady(func() {
		view, err := desktop.NewWorkspace()
		if err != nil {
			log.Fatal("无法载入原生界面：", err)
		}
		view.Connect(svc)
		const titleBarHeight = 52
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "DevKit", Width: 1170, Height: 760, MinWidth: 880, MinHeight: 600,
			StateKey: "workspace", TitleBarStyle: mygo.TitleBarHidden,
			// Keep the native 14 × 16 pt window buttons centered in the toolbar.
			TrafficLightPosition: &mygo.Point{X: 19, Y: (titleBarHeight - 16) / 2},
			Vibrancy:             mygo.VibrancySidebar,
			Content: ui.View(func() {
				bar := ui.Current().TitleBar()
				ui.Watch(bar.Get, func(b, _ ui.TitleBar) {
					view.SetTitleBar(max(titleBarHeight, int(b.Height)), int(b.Left))
				})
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
		window.OnClose(func(e *mygo.CloseEvent) {
			if !e.Quitting && svc.HasActive() {
				e.PreventDefault()
				window.Hide()
			}
		})
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if !svc.HasActive() || e.SessionEnding {
				return
			}
			r, err := mygo.Dialog.Message(mygo.MessageOptions{
				Type: mygo.MessageWarning, Message: "仍有任务正在执行",
				Detail:  "退出将中断下载或安装。关闭主窗口可以让任务在后台继续。",
				Buttons: []string{"继续任务", "退出 DevKit"}, DestructiveButtons: []int{1},
			})
			if err != nil || r.Button != 1 {
				e.PreventDefault()
			}
		})
		mygo.App.SetMenu(appMenu(view, show))
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func appMenu(view desktop.Workspace, show func()) *mygo.Menu {
	item := func(label, shortcut, destination string) *mygo.MenuItem {
		return &mygo.MenuItem{Label: label, Accelerator: shortcut, Click: func(*mygo.MenuItem, *mygo.Window) {
			show()
			view.Navigate(destination)
		}}
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: "DevKit", Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout, Label: "关于 DevKit"}, mygo.Separator(), item("设置…", "Cmd+,", "settings"),
			mygo.Separator(), {Role: mygo.RoleHide, Label: "隐藏 DevKit"}, {Role: mygo.RoleHideOthers, Label: "隐藏其他"},
			{Role: mygo.RoleUnhide, Label: "显示全部"}, mygo.Separator(), {Role: mygo.RoleQuit, Label: "退出 DevKit"},
		}},
		{Label: "文件", Submenu: []*mygo.MenuItem{{Role: mygo.RoleClose, Label: "关闭窗口"}}},
		{Role: mygo.RoleEditMenu, Label: "编辑"},
		{Label: "显示", Submenu: []*mygo.MenuItem{
			item("探索", "Cmd+1", "explore"), item("已安装", "Cmd+2", "installed"), item("下载管理", "Cmd+3", "downloads"), item("端口管理", "Cmd+4", "ports"),
			mygo.Separator(), item("搜索", "Cmd+F", "search"), item("刷新", "Cmd+R", "refresh"), item("切换侧边栏", "Cmd+Shift+S", "sidebar"),
			mygo.Separator(), {Role: mygo.RoleToggleFullScreen, Label: "切换全屏幕"},
		}},
		{Role: mygo.RoleWindowMenu, Label: "窗口"},
	})
}
