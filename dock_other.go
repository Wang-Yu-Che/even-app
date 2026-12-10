//go:build !darwin || ios || !cgo

package main

func setDockVisible(bool) {}
