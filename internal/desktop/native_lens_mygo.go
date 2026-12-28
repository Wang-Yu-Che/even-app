//go:build mygo

package desktop

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"strings"

	"even-glasses/internal/desktop/textwidth"
	"github.com/Wang-Yu-Che/even-g2-go/g2"
	"github.com/Wang-Yu-Che/even-g2-go/protocol"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type nativeImage struct {
	box    ui.Rect
	bitmap *ui.Bitmap
}
type nativeFrame struct {
	page  simulatorPage
	icons []nativeImage
}

// Snapshot the same geometry and bitmaps that were sent over BLE.
func makeFrame(page simulatorPage) *nativeFrame {
	f := &nativeFrame{page: page}
	add := func(icon *g2.StatusIcon) {
		if icon == nil || len(icon.BMP) == 0 {
			return
		}
		out := lensBitmap(icon.BMP, len(page.Overlays) > 0)
		if out == nil {
			return
		}
		f.icons = append(f.icons, nativeImage{ui.Rect{X: float32(icon.X), Y: float32(icon.Y), W: float32(icon.Width), H: float32(icon.Height)}, ui.NewBitmap(out)})
	}
	add(page.Icon)
	add(page.Divider)
	for i := range page.Overlays {
		add(&page.Overlays[i])
	}
	return f
}

func (d *nativeDesk) lens() {
	ui.DynamicOn(func() *nativeFrame { return d.frame.Get() }, func(frame *nativeFrame) {
		ui.Box().Style(s.Width(s.Fill), s.AspectRatio(2), s.Background(s.Hex("#020a07")), s.Radius(14)).Draw(func(p *ui.Painter, r ui.Rect) {
			page := frame.page
			k := min(r.W/576, r.H/288)
			if k <= 0 {
				return
			}
			green := s.Hex("#9bff9f")
			rect := func(x, y, w, h int) ui.Rect {
				return ui.Rect{X: r.X + float32(x)*k, Y: r.Y + float32(y)*k, W: float32(w) * k, H: float32(h) * k}
			}
			glyphs := func(line string, x, y int, kern bool, col s.Color) {
				letters := []rune(line)
				for i, ch := range letters {
					if x >= 576 {
						break
					}
					var next rune
					if kern && i+1 < len(letters) {
						next = letters[i+1]
					}
					if ch != ' ' && x >= 0 {
						layout := d.ctx.ShapeText(string(ch), s.FontSize(20*k), 40*k)
						p.Text(layout, r.X+float32(x)*k, r.Y+float32(y)*k, col)
					}
					x += textwidth.Advance(ch, next)
				}
			}
			drawText := func(st g2.TextStyle, content string, items *simulatorList) {
				if st.Width <= 0 || st.Height <= 0 {
					return
				}
				if st.BorderWidth > 0 {
					p.Border(rect(st.X, st.Y, st.Width, st.Height), green.Alpha(float32(st.BorderColor)/15), float32(st.BorderWidth)*k, float32(st.BorderRadius)*k)
				}
				pad := st.BorderWidth + st.PaddingLength
				x, y := st.X+pad, st.Y+pad
				p.Clip(rect(x, y, st.Width-2*pad, st.Height-2*pad), 0, func() {
					if items != nil {
						for i, label := range items.Items {
							if i*40 >= st.Height {
								break
							}
							if i == 0 && items.SelectBorder {
								p.Border(rect(x+1, y+1, items.ItemWidth-2, 38), green, k, 6*k)
							}
							glyphs(label, x+12, y+40*i+7, false, green)
						}
						return
					}
					for i, l := range strings.Split(content, "\n") {
						if i*27 >= st.Height {
							break
						}
						glyphs(l, x, y+27*i, page.Terminal, green)
					}
				})
			}
			drawText(page.Style, page.Text, page.List)
			if page.Info != nil {
				drawText(page.Info.Style, page.Info.Text, nil)
			}
			for _, icon := range frame.icons {
				b := icon.box
				p.Image(icon.bitmap, rect(int(b.X), int(b.Y), int(b.W), int(b.H)), ui.Contain)
			}
			for _, layers := range [][]protocol.EvenHubText{page.Clock, page.TextLayers} {
				for _, layer := range layers {
					g := layer.Geometry
					c := green
					if layer.TextColor != nil {
						c = green.Alpha(float32(*layer.TextColor) / 4)
					}
					p.Clip(rect(g.X, g.Y, g.Width, g.Height), 0, func() { glyphs(layer.Content, g.X, g.Y, true, c) })
				}
			}
		})
	})
}

func (d *nativeDesk) rail() {
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		ui.Text("实时预览").Style(heading)
		ui.Spacer()
		ui.Text("576 × 288").Style(muted)
	})
	d.lens()

	actionRow(func() { d.action("清屏", d.ClearDisplay); button("内容测试", func() { d.page.Set(2) }) })
	ui.Show(func() bool { return d.device.Get().SettingsKnown && d.device.Get().Connected }, func() {
		ui.Text(func() string {
			v := d.device.Get().Settings
			return fmt.Sprintf("电量 %d%%      亮度 %d%%", v.BatteryPercent, v.Brightness)
		}).Style(muted)
	})
	ui.Box().Style(s.Height(1), s.Background(s.Palette.Border))
	ui.Column().Style(s.Gap(14)).Children(func() {
		ui.Text("终端输入").Style(heading)
		ui.Textf("%s", d.terminalState).Style(muted)
		ui.Show(d.terminalOpen, func() {
			actionRow(func() {
				for _, op := range []string{"enable", "disable"} {
					label := "开启输入"
					if op == "disable" {
						label = "停止输入"
					}
					d.action(label, func() error { return d.TerminalInput(op, "") })
				}
			})
			send := func() {
				v := d.terminal.Peek()
				if v == "" || d.busy.Peek() {
					return
				}
				d.run(func() error {
					err := d.TerminalInput("text", v)
					if err == nil {
						d.ctx.Post(func() {
							if d.terminal.Peek() == v {
								d.terminal.Set("")
							}
						})
					}
					return err
				})
			}
			field := ui.TextInput(d.terminal).Placeholder("输入命令或中文").OnSubmit(send)
			field.Element.OnKey(func(e ui.KeyEvent) bool {
				if !d.TerminalActive() || d.TerminalGlobalCaptured() {
					return false
				}
				var k string
				switch e.Mods {
				case 0:
					k = map[ui.Key]string{ui.KeyUp: "up", ui.KeyDown: "down", ui.KeyLeft: "left", ui.KeyRight: "right", ui.KeyEscape: "esc", ui.KeyTab: "tab"}[e.Key]
					if d.terminal.Peek() == "" {
						if e.Key == ui.KeyEnter {
							k = "enter"
						}
						if e.Key == ui.KeyBackspace {
							k = "backspace"
						}
					}
				case ui.Ctrl:
					k = map[ui.Key]string{ui.KeyC: "ctrl-c", ui.KeyD: "ctrl-d", ui.KeyU: "ctrl-u", ui.KeyL: "ctrl-l", ui.KeyZ: "ctrl-z", ui.KeyR: "ctrl-r"}[e.Key]
				}
				if k == "" {
					return false
				}
				d.run(func() error { return d.TerminalInput("key", k) })
				return true
			})
			actionRow(func() {
				primary("发送", send)
				for _, key := range []string{"enter", "backspace", "ctrl-c", "tab", "esc", "up", "down", "left", "right", "ctrl-d", "ctrl-u", "ctrl-l", "ctrl-z", "ctrl-r"} {
					d.action(key, func() error { return d.TerminalInput("key", key) })
				}
			})
		}, func() {
			ui.Text("⌃ ⇧ T    快速切换键盘输入").Style(muted)
		})
	})
}

// The G2 encoder uses a 16-entry palette, high nibble first, bottom row first.
// Its 4-bit BMP is not supported by the standard x/image/bmp reader.
func lensBitmap(b []byte, transparent bool) *image.RGBA {
	if len(b) < 118 || string(b[:2]) != "BM" || binary.LittleEndian.Uint16(b[28:]) != 4 {
		return nil
	}
	width := int(binary.LittleEndian.Uint32(b[18:]))
	height := int(binary.LittleEndian.Uint32(b[22:]))
	start := int(binary.LittleEndian.Uint32(b[10:]))
	if width <= 0 || height <= 0 || width > 576 || height > 288 || start < 118 {
		return nil
	}
	stride := ((width+1)/2 + 3) &^ 3
	if start+stride*height > len(b) {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		row := b[start+(height-y-1)*stride:]
		for x := 0; x < width; x++ {
			index := row[x/2] >> 4
			if x%2 == 1 {
				index = row[x/2] & 15
			}
			gray := b[54+4*int(index)]
			alpha := byte(255)
			if transparent {
				alpha = gray
			}
			out.SetRGBA(x, y, color.RGBA{uint8(int(gray) * 155 / 255), gray, uint8(int(gray) * 159 / 255), alpha})
		}
	}
	return out
}
