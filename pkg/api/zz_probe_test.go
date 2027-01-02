package api_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Temporary: which file operations does Windows refuse while another reads?
func TestProbe(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.json")
	_ = os.WriteFile(file, []byte("x"), 0o600)
	_ = os.WriteFile(file+".new", []byte("y"), 0o600)
	r, err := os.Open(file)
	t.Logf("open: %v", err)
	t.Logf("replace a file that is open: %v", os.Rename(file+".new", file))
	t.Logf("move a file that is open: %v", os.Rename(file, file+".1"))
	_ = r.Close()
	t.Logf("replace after close: %v", os.Rename(file+".new", file))
	// one writer, one reader that polls as --background does, many times
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				_, _ = os.ReadFile(file)
				time.Sleep(time.Millisecond)
			}
		}
	}()
	failed := 0
	var last error
	for range 1000 {
		_ = os.WriteFile(file+".new", []byte("y"), 0o600)
		if err := os.Rename(file+".new", file); err != nil {
			failed++
			last = err
		}
	}
	close(stop)
	t.Logf("one reader: %d of 1000 replaces failed: %v", failed, last)
}
