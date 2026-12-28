//go:build mygo

package main

import (
	_ "embed"
	"even-glasses/internal/desktop"
)

//go:embed build/systray-glasses-template.png
var nativeTrayPNG []byte

func main() { desktop.RunNative(nativeTrayPNG) }
