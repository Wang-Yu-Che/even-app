//go:build !darwin || !cgo

package mediaview

import "github.com/Wang-Yu-Che/even-g2-go/g2"

const BitmapLyrics = false

func LyricsIcon([3]string) g2.StatusIcon { return g2.StatusIcon{} }
