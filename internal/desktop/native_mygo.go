//go:build mygo

package desktop

import (
	"even-glasses/internal/desktop/platform"
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"
)

// The optional official simulator is a separate process. Expose only its
// SDK bridge, never the React desktop entry point or arbitrary local paths.
func simulatorFiles() fs.FS {
	exe, err := os.Executable()
	if err == nil {
		resources := filepath.Join(filepath.Dir(exe), "..", "Resources", "simulator")
		if _, err := os.Stat(filepath.Join(resources, "frontend/dist/simulator.html")); err == nil {
			return os.DirFS(resources)
		}
	}
	return os.DirFS(".")
}

func RunNative(icon []byte) {
	if f := platform.OpenDiagnosticLog(); f != nil {
		defer f.Close()
	}
	assets = simulatorFiles()
	service := NewEvenService()
	defer service.ServiceShutdown()
	keyboard := newTerminalKeyboard(service)
	defer setKeyboardCaptured(false)
	mygo.App.WhenReady(func() {

		go keyboard.run(service.serviceContext)
		go func() { _ = startKeyboardTap(false) }()
		w := mygo.NewWindow(mygo.WindowOptions{MinWidth: 1090, MinHeight: 660, Title: "Even Glasses · MyGo", Width: 1250, Height: 810, Content: ui.View(func() { nativeHome(service) })})
		installNativeTray(w, service, keyboard, icon)

	})
	if err := mygo.App.Run(); err != nil {
		log.Print(err)
	}
}

type nativeDesk struct {
	*EvenService
	ctx                                             *ui.Context
	page                                            *ui.Signal[int]
	dark, busy                                      *ui.Signal[bool]
	terminalOpen                                    *ui.Signal[bool]
	notice                                          *ui.Signal[string]
	device                                          *ui.Signal[DeviceStatus]
	apps                                            *ui.Signal[[]MiniAppVisibility]
	found                                           *ui.Signal[[]DeviceCandidate]
	left, right                                     *ui.Signal[string]
	brightness, angle, height, depth, duration      *ui.Signal[float64]
	auto, head, experimental, half, celsius, prompt *ui.Signal[bool]
	text, list, path, schedule, terminal, mode      *ui.Signal[string]
	frame                                           *ui.Signal[*nativeFrame]
	task, imu, terminalState                        *ui.Signal[string]
	lastSettings                                    DeviceSettings
	samples                                         *ui.Signal[[]IMUSample]
	lastSeconds                                     int
	known                                           bool
}

var pages = []string{"首页", "Miniapp 管理", "内容测试", "设备设置", "开发者工具"}
var hints = []string{"设备与任务概览", "管理眼镜菜单中的应用与顺序", "把文字、列表或图片显示在眼镜上", "亮度、抬头显示与屏幕位置", "调试传感器、显示与连接"}
var muted = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
var heading = s.Of(s.FontSize(15), s.FontWeight(s.Bold))
var line = s.Of(s.Gap(9), s.Align(s.Center), s.Wrap(true))
var mint = s.Hex("#88edbb")
var ink = s.Hex("#102d29")

func nativeHome(service *EvenService) {

	d := &nativeDesk{
		EvenService: service,
		ctx:         ui.Current(),
		page:        ui.NewSignal(0), dark: ui.NewSignal(false), busy: ui.NewSignal(false), notice: ui.NewSignal(""),
		device: ui.NewSignal(service.Status()),
		apps:   ui.NewSignalFunc(service.MiniAppVisibility(), slices.Equal[[]MiniAppVisibility]),
		found:  ui.NewSignalFunc([]DeviceCandidate{}, slices.Equal[[]DeviceCandidate]),
		left:   ui.NewSignal(""), right: ui.NewSignal(""),
		brightness: ui.NewSignal(50.), angle: ui.NewSignal(20.), height: ui.NewSignal(6.), depth: ui.NewSignal(1.), duration: ui.NewSignal(5.),
		auto: ui.NewSignal(false), head: ui.NewSignal(false), experimental: ui.NewSignal(false), half: ui.NewSignal(false), celsius: ui.NewSignal(true), prompt: ui.NewSignal(false),
		text: ui.NewSignal("你好，Even G2"), list: ui.NewSignal("首页\n音乐\n终端"), path: ui.NewSignal(""),
		schedule: ui.NewSignal(`[{"id":1,"title":"示例日程","location":"办公室","time":"10:00","endTimestamp":0}]`),
		terminal: ui.NewSignal(""), mode: ui.NewSignal("文字"), terminalOpen: ui.NewSignal(false), terminalState: ui.NewSignal("从眼镜菜单打开终端"), task: ui.NewSignal(""), imu: ui.NewSignal(""),
		samples: ui.NewSignalFunc([]IMUSample{}, slices.Equal[[]IMUSample]), frame: ui.NewSignal(&nativeFrame{})}
	d.ctx.Post(func() { d.ctx.SetTheme(desktopTheme(d.dark.Peek())); d.refresh() })
	done := make(chan struct{})
	ui.OnCleanup(func() { close(done) })
	go func() {
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		var last simulatorPage
		first := true
		for {
			select {
			case <-done:
				return
			case <-tick.C:
				service.simulator.mu.Lock()
				page := service.simulator.page
				service.simulator.mu.Unlock()
				// Published pages are immutable. Skip unchanged frames without base64 encoding the BMPs.
				if first || !reflect.DeepEqual(page, last) {
					first = false
					last = page
					frame := makeFrame(page)
					d.ctx.Post(func() { d.frame.Set(frame) })
				}
				d.ctx.Post(d.refresh)
			}
		}
	}()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch), s.Background(s.Palette.Surface)).Children(func() {
		d.sidebar()
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(35, 28), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return pages[d.page.Get()] }).Style(s.FontSize(29), s.FontWeight(s.Bold))
				ui.Spacer()
				ui.Text(func() string {
					v := d.device.Get()
					if v.Connected {
						return "●   已连接"
					}
					if v.Connecting {
						return "●   正在连接"
					}
					return "○   未连接"
				}).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(13))
			})
			ui.Text(func() string { return hints[d.page.Get()] }).Style(muted)
			ui.DynamicOn(func() int { return d.page.Get() }, func(i int) {
				ui.ScrollView().Style(s.Grow(1), s.Gap(16), s.Padding(0, 4, 20)).Children(func() {
					[]func(){d.home, d.miniappsPage, d.display, d.settings, d.labs}[i]()
				})
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {

				ui.Textf("%s", d.notice).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Grow(1)).Selectable()
			})
		})
		ui.ScrollView().Style(s.Width(365), s.Padding(36, 22), s.Gap(16), s.Background(s.Palette.Background)).Children(d.rail)
	})
}

func (d *nativeDesk) refresh() {
	status := d.Status()
	if status != d.device.Peek() {
		d.device.Set(status)
		if !status.Connected {
			d.imu.Set("")
			d.samples.Set(nil)
		}
	}
	if status.SettingsKnown && (!d.known || d.lastSettings != status.Settings) {
		d.syncSettings(status.Settings)
	}
	d.known = status.SettingsKnown
	if status.DisplayDurationSeconds != d.lastSeconds {
		d.lastSeconds = status.DisplayDurationSeconds
		if d.lastSeconds > 0 {
			d.duration.Set(float64(d.lastSeconds))
		}
	}
	active, captured := d.TerminalActive(), d.TerminalGlobalCaptured()
	d.terminalOpen.Set(active && !captured)
	switch {
	case captured:
		d.terminalState.Set("全局键盘已接管 · Esc 退出")
	case active:
		d.terminalState.Set("终端已打开")
	default:
		d.terminalState.Set("从眼镜菜单打开终端")
	}
	c := d.CodexStatus()
	d.task.Set(strings.TrimSpace(c.State + "    " + c.Message + "\n" + strings.Join(c.Rows, "\n")))
	if d.page.Peek() == 4 && status.Connected {
		data := d.GetIMUDiagnostics()
		d.samples.Set(data.Samples)
		if !data.Active {
			d.imu.Set("采样已停止")
		} else if len(data.Samples) == 0 {
			d.imu.Set("等待第一帧…")
		}
		if n := len(data.Samples); data.Active && n > 0 {
			v := data.Samples[n-1]
			d.imu.Set(fmt.Sprintf("%d 帧     X %.3f     Y %.3f     Z %.3f", n, v.X, v.Y, v.Z))
		}
	}
}

func (d *nativeDesk) syncSettings(v DeviceSettings) {
	d.lastSettings = v
	d.brightness.Set(float64(v.Brightness))
	d.auto.Set(v.AutoBrightness)
	d.head.Set(v.HeadUpEnabled)
	d.angle.Set(float64(v.HeadUpAngle))
	d.height.Set(float64(v.ScreenHeight))
	d.depth.Set(float64(v.ScreenDepth))
}

// Read control values on the UI thread before handing a write to the BLE worker.
func (d *nativeDesk) run(action func() error) {
	if d.busy.Peek() {
		d.notice.Set("请等待当前操作完成")
		return
	}
	d.busy.Set(true)
	d.notice.Set("处理中…")
	go func() {
		err := action()
		d.ctx.Post(func() {
			d.busy.Set(false)
			if err != nil {
				d.notice.Set(err.Error())
			} else {
				if d.notice.Peek() == "处理中…" {
					d.notice.Set("操作已完成")
				}
			}
			d.refresh()
		})
	}()
}

func card(title string, body func()) {
	ui.Column().Style(s.Background(s.Palette.Background), s.Padding(23), s.Gap(16), s.Radius(18), s.NoShrink(true)).Children(func() { ui.Text(title).Style(heading); body() })
}
func actionRow(body func()) { ui.Row().Style(line).Children(body) }
func button(label string, fn func()) {
	ui.Button(label).Style(quietButton).OnClick(fn)
}
func primary(label string, fn func()) {
	ui.PrimaryButton(label).Style(s.Background(ink), s.TextColor(mint), s.Padding(9, 16), s.Radius(10), s.Hover(s.Background(s.Hex("#225648")))).OnClick(fn)
}
func (d *nativeDesk) action(label string, fn func() error) {
	ui.Button(label).Style(quietButton).Disabled(d.busy).OnClick(func() { d.run(fn) })
}
func rangeControl(label string, v *ui.Signal[float64], lo, hi float64) {
	ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.Width(92))
		ui.Slider(v, lo, hi).Style(s.Grow(1))
		ui.Textf("%.0f", v).Style(s.Width(36))
	})
}
