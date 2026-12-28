//go:build !darwin || !cgo

package mediaview

func coverSubjectMask([]byte, int, int) []float32 { return nil }
