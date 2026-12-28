//go:build mygo

package desktop

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *nativeDesk) motionPlot() {
	colors := []s.Color{s.Hex("#f57167"), s.Hex("#29b684"), s.Hex("#638df7")}
	actionRow(func() {
		for i, name := range []string{"X", "Y", "Z"} {
			ui.Text("━  "+name).Style(s.TextColor(colors[i]), s.FontWeight(s.Bold))
		}
	})
	ui.DynamicOnFunc(func() []IMUSample { return d.samples.Get() }, func(samples []IMUSample) {
		ui.Box().Style(s.Width(s.Fill), s.Height(125), s.Radius(10), s.Background(s.Palette.Surface)).Draw(func(p *ui.Painter, r ui.Rect) {
			for i := 1; i < 6; i++ {
				y := r.Y + r.H*float32(i)/6
				p.Line(r.X, y, r.X+r.W, y, 1, s.Palette.Border)
			}
			if len(samples) < 2 {
				return
			}
			start := samples[0].Millis
			span := max(1, samples[len(samples)-1].Millis-start)
			peak := float32(1)
			for _, v := range samples {
				peak = max(peak, float32(math.Abs(float64(v.X))), float32(math.Abs(float64(v.Y))), float32(math.Abs(float64(v.Z))))
			}
			var px float32
			var py [3]float32
			for i, v := range samples {
				x := r.X + r.W*float32((v.Millis-start)/span)
				for axis, value := range []float32{v.X, v.Y, v.Z} {
					y := r.Y + r.H*(.5-.44*value/peak)
					if i > 0 {
						p.Line(px, py[axis], x, y, 1.6, colors[axis])
					}
					py[axis] = y
				}
				px = x
			}
		})
	}, slices.Equal[[]IMUSample])
}
