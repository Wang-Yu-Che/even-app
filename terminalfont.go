package main

import (
	_ "embed"
	"encoding/json"
	"sort"
	"unicode/utf8"
)

// Font metrics from the MIT-licensed @evenrealities/pretext 0.1.4 package,
// dist/font_measure.js (fontData). Keep this snapshot aligned with the frontend
// dependency so native text and its dim completion layer share the same widths.
//
//go:embed assets/pretext-font-metrics.json
var terminalFontMetrics []byte

type terminalFontData struct {
	Fonts []terminalFont `json:"fonts"`
}

type terminalFont struct {
	Name       string        `json:"name"`
	Glyphs     map[rune]int  `json:"glyphs"`
	Ranges     [][2]rune     `json:"ranges"`
	Exceptions map[rune]int  `json:"exceptions"`
	Default    int           `json:"default_adv_w"`
	Kern       *terminalKern `json:"kern"`
}

type terminalKern struct {
	RightCount int          `json:"right_cnt"`
	Left       map[rune]int `json:"cp_to_left"`
	Right      map[rune]int `json:"cp_to_right"`
	Values     []int        `json:"values"`
}

var terminalFonts = loadTerminalFonts()

func loadTerminalFonts() []terminalFont {
	var data terminalFontData
	if err := json.Unmarshal(terminalFontMetrics, &data); err != nil {
		panic(err)
	}
	return data.Fonts
}

// terminalAdvance mirrors pretext's LVGL rounding in 1/16-pixel font units,
// including kerning to the following glyph.
func terminalAdvance(r, next rune) int {
	for _, font := range terminalFonts {
		if raw, ok := font.Glyphs[r]; ok {
			if raw == 0 && r >= ' ' {
				return 4
			}
			kern := 0
			if font.Kern != nil && next != 0 {
				left, right := font.Kern.Left[r], font.Kern.Right[next]
				if left > 0 && right > 0 {
					kern = font.Kern.Values[(left-1)*font.Kern.RightCount+right-1]
				}
			}
			return (raw + kern + 8) >> 4
		}
		if font.Name == "cn" {
			index := sort.Search(len(font.Ranges), func(i int) bool { return font.Ranges[i][1] >= r })
			if index < len(font.Ranges) && font.Ranges[index][0] <= r {
				raw, ok := font.Exceptions[r]
				if !ok {
					raw = font.Default
				}
				if raw == 0 && r >= ' ' {
					return 4
				}
				return (raw + 8) >> 4
			}
		}
	}
	if r >= ' ' {
		return 4
	}
	return 0
}

func terminalTextWidth(text string) int {
	width := 0
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		text = text[size:]
		var next rune
		if text != "" {
			next, _ = utf8.DecodeRuneInString(text)
		}
		width += terminalAdvance(r, next)
	}
	return width
}

// terminalJoinWidth is the natural start of the dim suffix when both strings
// are typeset on one line, including the kerning pair across their boundary.
func terminalJoinWidth(text, suffix string) int {
	width := terminalTextWidth(text)
	if text == "" || suffix == "" {
		return width
	}
	last, _ := utf8.DecodeLastRuneInString(text)
	first, _ := utf8.DecodeRuneInString(suffix)
	return width + terminalAdvance(last, first) - terminalAdvance(last, 0)
}
