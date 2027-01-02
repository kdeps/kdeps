//go:build !windows

package logging

import "os"

// enableVirtualTerminal is a no-op on platforms whose terminals already
// interpret ANSI escape sequences natively.
func enableVirtualTerminal(_ *os.File) bool { return true }

// EnableVirtualTerminal reports whether the terminal f shows ANSI colors. On
// Windows it turns them on first.
func EnableVirtualTerminal(f *os.File) bool { return enableVirtualTerminal(f) }
