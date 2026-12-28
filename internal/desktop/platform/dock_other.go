//go:build !darwin || ios || !cgo

package platform

func SetDockVisible(bool) {}
