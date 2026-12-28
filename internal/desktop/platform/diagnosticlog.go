package platform

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
)

// Retain application lifecycle and BLE acknowledgement diagnostics across
// restarts. The terminal writer logs only sizes, timings and errors.
func OpenDiagnosticLog() *os.File {
	dir, err := os.UserCacheDir()
	if runtime.GOOS == "darwin" {
		if home, homeErr := os.UserHomeDir(); homeErr == nil {
			dir, err = filepath.Join(home, "Library", "Logs"), nil
		}
	}
	if err != nil {
		return nil
	}
	dir = filepath.Join(dir, "Even Glasses")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil
	}
	path := filepath.Join(dir, "even-app.log")
	if info, err := os.Stat(path); err == nil && info.Size() >= 2*1024*1024 {
		_ = os.Rename(path, path+".previous")
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil
	}
	log.SetOutput(io.MultiWriter(os.Stderr, file))
	log.Printf("[app] started pid=%d", os.Getpid())
	return file
}
