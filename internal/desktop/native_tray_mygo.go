//go:build mygo

package desktop

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
)

func installNativeTray(w *mygo.Window, service *EvenService, keyboard *terminalKeyboard, icon []byte) {
	show := func() { w.Show(); w.Focus() }
	status := &mygo.MenuItem{Label: "眼镜当前无显示", Disabled: true}
	items := []*mygo.MenuItem{status, mygo.Separator()}
	var lines [8]*mygo.MenuItem
	for i := range lines {
		lines[i] = &mygo.MenuItem{Label: " ", Disabled: true, Hidden: true}
		items = append(items, lines[i])
	}
	input := &mygo.MenuItem{Label: "终端输入 · ⌃⇧T", Click: func(*mygo.MenuItem, *mygo.Window) { keyboard.toggle() }}
	exit := &mygo.MenuItem{Label: "关闭眼镜终端", Click: func(*mygo.MenuItem, *mygo.Window) { keyboard.exit() }}
	items = append(items, mygo.Separator(), input, exit, mygo.Separator(), &mygo.MenuItem{Label: "显示 Even Glasses", Click: func(*mygo.MenuItem, *mygo.Window) { show() }}, &mygo.MenuItem{Role: mygo.RoleQuit})
	menu := mygo.NewMenu(items)
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: icon, IconIsTemplate: true, ToolTip: "Even Glasses · MyGo", Menu: menu})
	if err != nil {
		log.Print(err)
		return
	}
	w.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			w.Hide()
		}
	})
	mygo.App.OnActivate(func(visible bool) {
		if !visible {
			show()
		}
	})
	stop := make(chan struct{})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { close(stop); tray.Destroy() })
	go func() {
		tick := time.NewTicker(350 * time.Millisecond)
		defer tick.Stop()
		var previous string
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				label, title, rows := trayPreview(service.CodexStatus())
				captured := keyboardCaptured()
				active := service.TerminalActive()
				if captured {
					label, title, rows = " ⌨", "终端键盘已接管 · Esc 退出", nil
				} else if msg := keyboard.status(); msg != "" {
					title = msg
				}
				key := fmt.Sprint(label, title, rows, captured, active)
				if key == previous {
					continue
				}
				previous = key
				mygo.RunOnMain(func() {
					select {
					case <-stop:
						return
					default:
					}
					tray.SetTitle(label)
					status.SetLabel(title)
					if captured {
						input.SetLabel("退出终端输入 · Esc")
					} else {
						input.SetLabel("终端输入 · ⌃⇧T")
					}
					exit.SetVisible(active && !captured)
					for i, item := range lines {
						if i < len(rows) {
							item.SetLabel(rows[i])
						}
						item.SetVisible(i < len(rows))
					}
				})
			}
		}
	}()
}
