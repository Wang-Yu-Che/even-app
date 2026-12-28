//go:build mygo

package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Use the same stroke weight for the product mark and the navigation glyphs.
func outline(path string) *ui.SVG {
	icon, err := ui.ParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><path d="` + path + `" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
	if err != nil {
		panic(err)
	}
	return icon
}

var navigationGlyphs = []*ui.SVG{
	outline("M3 10L12 3L21 10V20H15V14H9V20H3Z"),
	outline("M3 3H10V10H3ZM14 3H21V10H14ZM3 14H10V21H3ZM14 14H21V21H14Z"),
	outline("M3 5H21V18H3ZM8 21H16M12 18V21M7 9H14M7 13H11"),
	outline("M3 6H6M10 6H21M3 12H14M18 12H21M3 18H6M10 18H21M6 6A2 2 0 1 1 10 6A2 2 0 1 1 6 6M14 12A2 2 0 1 1 18 12A2 2 0 1 1 14 12M6 18A2 2 0 1 1 10 18A2 2 0 1 1 6 18"),
	outline("M7 7L2 12L7 17M17 7L22 12L17 17M14 4L10 20"),
}
var eyeglasses = outline("M2 13L4 6Q4.5 4 7 5M22 13L20 6Q19.5 4 17 5M10 14Q12 12 14 14M2 14A4 4 0 1 1 10 14A4 4 0 1 1 2 14M14 14A4 4 0 1 1 22 14A4 4 0 1 1 14 14")
var moon = outline("M21 14A9.3 9.3 0 0 1 10 3A9.2 9.2 0 1 0 21 14Z")
var sun = outline("M8 12A4 4 0 1 1 16 12A4 4 0 1 1 8 12M12 2V4M12 20V22M2 12H4M20 12H22M5 5L6.5 6.5M17.5 17.5L19 19M5 19L6.5 17.5M17.5 6.5L19 5")

func (d *nativeDesk) sidebar() {
	ui.Column().Style(s.Width(192), s.Padding(33, 14, 22), s.Gap(6), s.Background(s.Palette.Background)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Padding(0, 5)).Children(func() {
			ui.Box().Style(s.Width(34), s.Height(34), s.Radius(11), s.Background(ink), s.Align(s.Center), s.Justify(s.Center)).Children(func() { ui.Icon(eyeglasses).Style(s.TextColor(mint), s.FontSize(25)) })
			ui.Text("Even Glasses").Style(s.FontWeight(s.Bold), s.FontSize(17))
		})
		ui.Box().Style(s.Height(30))
		for i, label := range pages {
			ui.Dynamic(func() {
				fg, bg := s.Palette.TextMuted, s.Transparent
				if d.page.Get() == i {
					fg, bg = s.Hex("#106550"), s.Hex("#e1f6ed")
					if d.dark.Get() {
						fg, bg = mint, ink
					}
				}
				ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Height(44), s.Padding(0, 15), s.Direction(s.Horizontal), s.Gap(13), s.Align(s.Center), s.Radius(11), s.Background(bg), s.Hover(s.Background(s.Hex("#52bf99").Alpha(.14)))).OnClick(func() { d.page.Set(i) }).Children(func() {
					ui.Icon(navigationGlyphs[i]).Style(s.FontSize(19), s.TextColor(fg))
					ui.Text(label).Style(s.FontSize(14), s.TextColor(fg), s.FontWeight(s.Medium))
				})
			})
		}
		ui.Spacer()
		ui.ButtonBase().Label("切换主题").Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12), s.Padding(12, 15), s.Radius(10), s.Hover(s.Background(s.Palette.Surface))).OnClick(func() {
			dark := !d.dark.Peek()
			d.dark.Set(dark)
			d.ctx.SetTheme(desktopTheme(dark))
		}).Children(func() {
			ui.Icon(func() *ui.SVG {
				if d.dark.Get() {
					return sun
				}
				return moon
			}).Style(s.FontSize(18), s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string {
				if d.dark.Get() {
					return "浅色模式"
				}
				return "深色模式"
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
	})
}

var quietButton = s.Of(s.Radius(9), s.Padding(9, 14), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(0), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Hex("#59ba9e").Alpha(.18))))

// A single vector maintains crisp frame edges at Retina and regular scales.
var lensSketch = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 220 124" width="220" height="124">
<g fill="none" stroke="currentColor" stroke-linejoin="round" stroke-linecap="round">
<path stroke-width="2.4" d="M8 45Q31 39 89 52Q101 54 106 59Q117 59 125 58Q152 53 208 61L207 69Q203 70 202 78C198 98 188 108 164 106C139 104 130 91 125 70Q114 62 104 69C99 91 88 101 62 99C35 97 22 85 18 62Q17 54 8 53Z"/>
<path stroke-width="1.2" d="M23 53C37 46 93 55 98 62C99 87 82 98 58 94Q25 90 23 53ZM131 66C146 59 186 61 200 67C198 92 188 105 163 102Q137 100 131 66Z"/>
<path stroke-width="2.2" d="M9 45L99 19Q108 16 118 20L146 31M208 61L191 26Q189 22 181 21L154 17Q148 16 146 21M9 53L111 25Q118 24 128 27L158 37M202 60L188 32Q186 28 180 28L150 23"/>
<path stroke-width="1" d="M11 49L20 48M199 64L206 65M50 58L36 70M58 58L41 73M154 70L144 79M159 71L148 82"/>
</g></svg>`))

func productSketch() {
	ui.Box().Style(s.Position(s.Absolute), s.Right(20), s.Top(5), s.Width(184), s.Height(136)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Icon(lensSketch, r, s.Hex("#67bc9f"))
	})
}

func desktopTheme(dark bool) *ui.Theme {
	theme := ui.LightTheme()
	theme.Background = s.Hex("#ffffff")
	theme.Surface = s.Hex("#f4f6f5")
	theme.Accent = s.Hex("#17745c")
	theme.AccentHover = s.Hex("#105e4b")
	theme.AccentPressed = ink
	theme.AccentText = s.Hex("#ffffff")
	if dark {
		theme = ui.DarkTheme()
		theme.Background = s.Hex("#192321")
		theme.Surface = s.Hex("#101715")
		theme.Accent = mint
		theme.AccentHover = s.Hex("#a3f7d2")
		theme.AccentPressed = s.Hex("#6cdba8")
		theme.AccentText = ink
	}
	return theme
}
