//go:build mygo

package desktop

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"os"
	"strings"
)

func (d *nativeDesk) home() {
	ui.Column().Style(s.Background(ink), s.Radius(20), s.Padding(25), s.Gap(16), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			productSketch()
			ui.Text(func() string {
				v := d.device.Get()
				if v.Connected && v.DeviceName != "" {
					return v.DeviceName
				}
				return "Even G2"
			}).Style(s.TextColor(s.Hex("#f5fff9")), s.MaxWidth(240), s.FontSize(26), s.FontWeight(s.Bold))
		})
		ui.Text(func() string {
			v := d.device.Get()
			state := func(raw string) string {
				switch strings.ToLower(raw) {
				case "scanning":
					return "扫描中"
				case "connected", "ready":
					return "已连接"
				case "connecting":
					return "连接中"
				case "disconnected", "idle", "":
					return "未连接"
				}
				return raw
			}
			return fmt.Sprintf("左镜腿   %s       右镜腿   %s", state(v.LeftState), state(v.RightState))
		}).Style(s.FontSize(13), s.TextColor(s.Hex("#bedad0")))
		actionRow(func() {
			ui.DynamicOn(func() bool { v := d.device.Get(); return v.Connected || v.Connecting }, func(active bool) {
				label := "连接眼镜"
				if active {
					label = "断开连接"
					if d.device.Peek().Connecting {
						label = "取消连接"
					}
				}
				ui.Button(label).Style(s.Background(mint), s.TextColor(ink), s.BorderWidth(0), s.Radius(10), s.Padding(10, 18), s.Hover(s.Background(s.Hex("#b3f8d2")))).OnClick(func() {
					if d.device.Peek().Connected || d.device.Peek().Connecting {
						d.run(d.Disconnect)
					} else {
						d.run(func() error { _, err := d.Connect(); return err })
					}
				})
			})
			ui.Button("扫描设备").Style(s.Background(s.Hex("#254a43")), s.TextColor(s.Hex("#e8fff3")), s.BorderWidth(0), s.Radius(10), s.Padding(10, 18), s.Hover(s.Background(s.Hex("#38675c")))).OnClick(func() {
				d.run(func() error {
					found, err := d.ScanCandidates()
					d.ctx.Post(func() {
						d.found.Set(found)
						d.left.Set("")
						d.right.Set("")
						for _, v := range found {
							if v.Arm == "LEFT" && d.left.Peek() == "" {
								d.left.Set(v.Address)
							}
							if v.Arm == "RIGHT" && d.right.Peek() == "" {
								d.right.Set(v.Address)
							}
						}
						if len(found) == 0 && err == nil {
							d.notice.Set("没有发现附近的眼镜")
						}
					})
					return err
				})
			})
		})
	})
	ui.Show(func() bool { return len(d.found.Get()) > 0 || d.device.Get().LastError != "" }, func() {
		card("扫描与连接", func() {
			ui.Dynamic(func() {
				devices := d.found.Get()
				for _, v := range devices {
					target := d.left
					if v.Arm == "RIGHT" {
						target = d.right
					} else if v.Arm != "LEFT" {
						continue
					}
					actionRow(func() {
						ui.Text(fmt.Sprintf("%s   %s   %d dBm", v.Arm, v.Name, v.RSSI))
						ui.Spacer()
						ui.Button(func() string {
							if target.Get() == v.Address {
								return "已选中"
							}
							return "选择"
						}).OnClick(func() { target.Set(v.Address) })
					})
				}
				if len(devices) > 0 {
					button("连接所选镜腿", func() {
						l, r := d.left.Peek(), d.right.Peek()
						if l == "" || r == "" {
							d.notice.Set("请分别选择左右镜腿")
							return
						}
						d.run(func() error { _, err := d.ConnectDevice(l, r); return err })
					})
				}
			})
			ui.Show(func() bool { return d.device.Get().LastError != "" }, func() {
				ui.Text(func() string { return d.device.Get().LastError }).Style(muted)
			})
		})
	})
	card("日常操作", func() {
		actionRow(func() {
			d.action("眼镜主页", d.ShowDashboard)
			button("内容测试", func() { d.page.Set(2) })
			button("设备设置", func() { d.page.Set(3) })
		})
	})
	card("AI 任务同步", func() {
		ui.Text(func() string {
			if v := strings.TrimSpace(d.task.Get()); v != "" {
				return v
			}
			return "暂无正在运行的任务"
		}).Style(muted).Selectable()

	})
}

func (d *nativeDesk) miniappsPage() {
	card("眼镜菜单", func() {
		ui.Text("用箭头调整顺序，关闭后从眼镜菜单隐藏").Style(muted)
		ui.Dynamic(func() {
			apps := d.apps.Get()
			for i, a := range apps {
				actionRow(func() {
					ui.Text(a.Name).Style(s.Grow(1))
					label := "已隐藏"
					if a.Visible {
						label = "已显示"
					}
					change := func(fn func() error) {
						d.run(func() error {
							err := fn()
							items := d.MiniAppVisibility()
							d.ctx.Post(func() { d.apps.Set(items) })
							return err
						})
					}
					button(label, func() { change(func() error { return d.SetMiniAppVisible(a.ID, !a.Visible) }) })
					if i > 0 {
						button("↑", func() { change(func() error { return d.MoveMiniApp(a.ID, true) }) })
					}
					if i+1 < len(apps) {
						button("↓", func() { change(func() error { return d.MoveMiniApp(a.ID, false) }) })
					}
				})
			}
		})
	})
	card("贪吃蛇 Demo", func() {
		restart := func() { d.GameStart() }
		actionRow(func() {
			primary("开始 / 重新开始", restart)
			for i, key := range []string{"w", "a", "s", "d"} {
				button([]string{"↑", "←", "↓", "→"}[i], func() { d.GameInput(key) })
			}
		})
		ui.Text("W A S D 转向，R 重新开始").Style(muted)
		for key, value := range map[ui.Key]string{ui.KeyW: "w", ui.KeyA: "a", ui.KeyS: "s", ui.KeyD: "d"} {
			ui.Shortcut(0, key, func() { d.GameInput(value) })
		}
		ui.Shortcut(0, ui.KeyR, restart)
	})
}

func (d *nativeDesk) display() {
	card("发送到眼镜", func() {
		actionRow(func() {
			for _, name := range []string{"文字", "列表", "图片"} {
				button(name, func() { d.mode.Set(name) })
			}
		})
		ui.DynamicOn(func() string { return d.mode.Get() }, func(mode string) {
			switch mode {
			case "文字":
				ui.TextArea(d.text).Style(s.Height(148))
				ui.Switch(d.prompt, "长文提词器")
				primary("发送文字", func() {
					value, prompt := d.text.Peek(), d.prompt.Peek()
					d.run(func() error {
						if prompt {
							return d.ShowTeleprompter(value)
						}
						return d.ShowNativeText(value)
					})
				})
			case "列表":
				ui.TextArea(d.list).Style(s.Height(148))
				primary("发送列表", func() { rows := strings.Split(d.list.Peek(), "\n"); d.run(func() error { return d.ShowList(rows) }) })
			case "图片":
				ui.Textf("%s", d.path).Selectable()
				ui.DynamicOn(func() string { return d.path.Get() }, func(path string) {
					if path != "" {
						data, err := os.ReadFile(path)
						if err != nil {
							ui.Text(err.Error())
							return
						}
						preview, err := ui.DecodeBitmap(data)
						if err != nil {
							ui.Text("请选择 PNG 或 JPEG 图片")
							return
						}
						ui.Image(preview).Style(s.Height(150), s.Width(s.Fill), s.Radius(10))
					}
				})
				actionRow(func() {
					button("选择 PNG / JPEG", func() {
						paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{})
						if err != nil {
							d.notice.Set(err.Error())
						} else if len(paths) > 0 {
							d.path.Set(paths[0])
						}
					})
					primary("发送图片", func() {
						path := d.path.Peek()
						d.run(func() error {
							data, err := os.ReadFile(path)
							if err != nil {
								return err
							}
							return d.ShowImage(base64.StdEncoding.EncodeToString(data))
						})
					})
				})
			}
		})
		d.action("清屏", d.ClearDisplay)
	})
	card("显示时长", func() {
		rangeControl("秒", d.duration, 1, 300)
		button("保存时长", func() {
			seconds := int(d.duration.Peek())
			d.run(func() error { return d.SetDisplayDuration(seconds) })
		})
	})
}

func (d *nativeDesk) settings() {
	button("读取设备设置", func() {
		d.run(func() error {
			v, err := d.RequestDeviceSettings()
			if err == nil {
				d.ctx.Post(func() { d.syncSettings(v) })
			}
			return err
		})
	})
	card("亮度", func() {
		rangeControl("亮度", d.brightness, 0, 100)
		ui.Switch(d.auto, "自动亮度")
		button("应用亮度", func() {
			v, a := int(d.brightness.Peek()), d.auto.Peek()
			d.run(func() error { return d.SetBrightness(v, a) })
		})
	})
	card("抬头显示", func() {
		ui.Switch(d.head, "启用抬头显示")
		rangeControl("角度", d.angle, 0, 60)
		button("应用抬头显示", func() { v, a := d.head.Peek(), int(d.angle.Peek()); d.run(func() error { return d.SetHeadUp(v, a) }) })
	})
	card("列表伙伴", func() {
		actionRow(func() {
			for _, mode := range []string{"qingzhu", "xiaojiaqi"} {
				name := "青竹"
				if mode == "xiaojiaqi" {
					name = "小佳琪"
				}
				d.action(name, func() error { return d.SetListBuddyMode(mode) })
			}
		})
	})
	card("屏幕位置", func() {
		rangeControl("画面高度", d.height, 0, 12)
		rangeControl("距离", d.depth, 0, 2)
		button("应用位置", func() {
			h, z := int(d.height.Peek()), int(d.depth.Peek())
			d.run(func() error { return d.SetScreenPosition(h, z) })
		})
	})
	card("设备参数", func() {
		ui.Text(func() string {
			v := d.device.Get()
			if !v.SettingsKnown {
				return "等待读取设备设置"
			}
			x := v.Settings
			return fmt.Sprintf("电量 %d%%    佩戴检测 %t    静音 %t\n左固件 %s    右固件 %s", x.BatteryPercent, x.WearDetection, x.SilentMode, x.LeftFirmwareVersion, x.RightFirmwareVersion)
		}).Selectable()
	})
}

func (d *nativeDesk) labs() {
	card("IMU 诊断", func() {
		actionRow(func() {
			d.action("开始采样", func() error { return d.SetIMUDiagnostics(true) })
			d.action("停止采样", func() error { return d.SetIMUDiagnostics(false) })
		})
		d.motionPlot()
		ui.Textf("%s", d.imu).Selectable()
	})
	card("官方模拟器", func() { d.action("打开原生模拟器", d.StartNativeSimulator) })
	card("设备连接信息", func() {
		ui.Text(func() string {
			v := d.device.Get()
			return fmt.Sprintf("%s   %s\n左臂 %s    右臂 %s", v.DeviceName, v.DeviceID, v.LeftState, v.RightState)
		}).Selectable()
	})
	card("眼镜主页", func() {
		ui.Switch(d.experimental, "启用实验功能")
		actionRow(func() { ui.Switch(d.half, "12 小时制"); ui.Switch(d.celsius, "摄氏温度") })
		actionRow(func() {
			d.action("显示主页", d.ShowDashboard)
			ui.Button("应用配置").Disabled(func() bool { return !d.experimental.Get() || d.busy.Get() }).OnClick(func() {
				h, c, x := d.half.Peek(), d.celsius.Peek(), d.experimental.Peek()
				d.run(func() error { return d.ConfigureDashboard([]int{1, 2, 3, 4, 5}, h, c, x) })
			})
		})
		ui.Text("日程 JSON   ·   一条日程对应一个对象").Style(muted)
		ui.TextArea(d.schedule).Style(s.Height(100))
		actionRow(func() {
			ui.Button("推送日程").Disabled(func() bool { return !d.experimental.Get() || d.busy.Get() }).OnClick(func() {
				raw, x := d.schedule.Peek(), d.experimental.Peek()
				d.run(func() error {
					var items []DashboardScheduleItem
					if err := json.Unmarshal([]byte(raw), &items); err != nil {
						return err
					}
					return d.PushDashboardSchedule(items, x)
				})
			})
			ui.Button("清空日程").Disabled(func() bool { return !d.experimental.Get() || d.busy.Get() }).OnClick(func() { x := d.experimental.Peek(); d.run(func() error { return d.ClearDashboardSchedule(x) }) })
		})
	})
	card("镜片校准", func() {
		button("发送校准页", func() { d.run(func() error { _, err := d.LensCalibration(); return err }) })
	})
	card("麦克风与输入", func() {
		actionRow(func() {
			ui.Button("开启麦克风").Disabled(func() bool { return d.busy.Get() || d.device.Get().AudioActive }).OnClick(func() { d.run(d.StartMicrophone) })
			ui.Button("停止麦克风").Disabled(func() bool { return d.busy.Get() || !d.device.Get().AudioActive }).OnClick(func() { d.run(d.StopMicrophone) })
		})
		ui.Text(func() string {
			v := d.device.Get()
			e := v.LastEvent
			return fmt.Sprintf("音频帧 %d     %.1f KiB\n最近事件  %s  %s  %s  %s   #%d", v.AudioFrames, float64(v.AudioBytes)/1024, e.Kind, e.Type, e.Name, e.ItemName, e.ItemIndex)
		})
	})
	card("连接诊断", func() {
		ui.Text(func() string {
			v := d.device.Get()
			return fmt.Sprintf("自动重连 %d 次\n%s  %s", v.ReconnectCount, v.LastErrorAt, v.LastError)
		}).Selectable()
	})
	card("任务同步诊断", func() { ui.Textf("%s", d.task).Selectable() })
}
