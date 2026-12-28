//go:build !mygo

package main

import (
	"embed"

	"even-glasses/internal/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/systray-glasses-template.png
var systrayGlassesTemplate []byte

func main() {
	desktop.Run(assets, systrayGlassesTemplate)
}
