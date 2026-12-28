//go:build mygo

package desktop

import (
	"testing"

	"github.com/Wang-Yu-Che/even-g2-go/protocol"
)

func TestNativeLensBMP(t *testing.T) {
	// Odd width exercises nibble padding. The second row is stored first.
	b, err := protocol.EncodeBMP4(3, 2, func(x, y int) uint8 { return [2][3]byte{{15, 8, 0}, {1, 3, 12}}[y][x] })
	if err != nil {
		t.Fatal(err)
	}
	for _, transparent := range []bool{true, false} {
		img := lensBitmap(b, transparent)
		if img == nil {
			t.Fatal("missing image")
		}
		for y, row := range [2][3]byte{{255, 136, 0}, {17, 51, 204}} {
			for x, g := range row {
				got := img.RGBAAt(x, y)
				a := byte(255)
				if transparent {
					a = g
				}
				if got.G != g || got.A != a {
					t.Fatalf("pixel (%d,%d): got %v, want G=%d A=%d", x, y, got, g, a)
				}
			}
		}
	}
	for _, n := range []int{0, 10, 117, len(b) - 1} {
		if lensBitmap(b[:n], false) != nil {
			t.Errorf("accepted truncated BMP of %d bytes", n)
		}
	}
}
