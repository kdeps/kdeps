// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build unix

package modelguard

import (
	"os"
	"syscall"
)

// killChild kills the server and every process it started: a llamafile
// starts through sh, so the server can be a grandchild.
func killChild(p *os.Process) {
	_ = syscall.Kill(-p.Pid, syscall.SIGKILL)
	_ = p.Kill()
}

// bindChild needs nothing on Unix: childAttr does the work.
func bindChild(*os.Process) {}
