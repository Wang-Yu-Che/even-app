//go:build !darwin || ios || !cgo

package desktop

import "errors"

func startKeyboardTap(bool) error { return errors.New("全局终端键盘目前仅支持 macOS") }
func beginKeyboardCapture() bool  { return false }
func setKeyboardCaptured(bool)    {}
func keyboardCaptured() bool      { return false }
