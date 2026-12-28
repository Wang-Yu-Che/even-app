package textwidth

import "strings"

const cjkUnits = 20
const Ellipsis = "…"

// Rounded-up advances from @evenrealities/pretext 0.1.4, in pixels.
// Rounding each glyph up leaves room for firmware rasterization differences.
var latinAdvances = [...]int{
	5, 4, 6, 15, 13, 14, 16, 4, 7, 7, 8, 10, 5, 10, 5, 8,
	12, 8, 12, 12, 13, 12, 12, 13, 12, 12, 4, 5, 10, 10, 10, 12,
	17, 14, 12, 12, 12, 11, 11, 12, 12, 6, 9, 12, 10, 16, 12, 12,
	12, 12, 12, 12, 12, 12, 14, 16, 14, 14, 13, 7, 8, 7, 10, 9,
	0, 12, 11, 11, 11, 11, 10, 11, 11, 4, 7, 10, 4, 16, 11, 11,
	11, 11, 8, 11, 8, 12, 12, 16, 12, 12, 10, 9, 4, 9, 16,
}

func Character(character rune) int {
	if character >= ' ' && character <= '~' {
		return max(5, latinAdvances[character-' '])
	}
	switch character {
	case '·':
		return 5
	case '…', '×':
		return 10
	default:
		return cjkUnits
	}
}

// Text measures a string in glyph units, which is what the firmware lays
// out by. Counting runes instead would let a row of Chinese overflow while a
// row of ASCII wastes half the line.
func Text(text string) int {
	units := 0
	for _, character := range text {
		units += Character(character)
	}
	return units
}

func Fits(text string, budget int) bool { return Text(text) <= budget }

// Truncate clips to the budget, charging the ellipsis against it so the
// result is always inside the row.
func Truncate(text string, budget int) string {
	text = strings.TrimSpace(text)
	if Text(text) <= budget {
		return text
	}
	limit := budget - Text(Ellipsis)
	var clipped strings.Builder
	used := 0
	for _, character := range text {
		width := Character(character)
		if used+width > limit {
			break
		}
		clipped.WriteRune(character)
		used += width
	}
	return strings.TrimRight(clipped.String(), " ") + Ellipsis
}

// --- calibration ----------------------------------------------------------------
