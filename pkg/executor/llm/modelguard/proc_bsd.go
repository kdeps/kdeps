// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build unix && !linux

package modelguard

import "syscall"

// childAttr puts the server in its own process group. macOS and the BSDs
// cannot kill a child when its parent dies, so a guard killed with -9
// leaves the server up.
func childAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}
