// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build windows

package llm

import "syscall"

// detachedAttr puts the guard in its own process group: a Ctrl+C in the
// console reaches kdeps, and kdeps ends its lease.
func detachedAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
