// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build linux

package modelguard

import (
	"os"
	"syscall"
)

// childAttr puts the server in its own process group, and Linux kills it
// when the guard dies, a kill -9 included.
func childAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
}

// bindChild has nothing to do: Pdeathsig kills the server.
func bindChild(*os.Process) {}

func unbindChild() {}
