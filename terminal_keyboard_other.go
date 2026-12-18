//go:build !darwin || ios || !cgo

package main

import "errors"

func startKeyboardTap(bool) error { return errors.New("全局终端键盘目前仅支持 macOS") }
func setKeyboardCaptured(bool)    {}
func keyboardCaptured() bool      { return false }
