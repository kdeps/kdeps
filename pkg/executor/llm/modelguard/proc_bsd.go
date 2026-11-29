// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build unix && !linux

package modelguard

import (
	"os"
	"strconv"
	"syscall"
)

// watchdog is the write end of the pipe to the watcher. The kernel closes it
// when the guard dies in any way, a kill -9 included.
//
//nolint:gochecknoglobals // one watcher for the guard process
var watchdog *os.File

// childAttr puts the server in its own process group.
func childAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}

// watcherScript kills the server group when the pipe closes with no "done":
// macOS and the BSDs have no Pdeathsig.
const watcherScript = `read x; [ "$x" = done ] || kill -KILL -- "-$1"`

// bindChild starts a watcher that kills the server when the guard dies.
func bindChild(p *os.Process) {
	r, w, err := os.Pipe()
	if err != nil {
		return
	}
	defer r.Close()
	null, err := os.Open(os.DevNull)
	if err != nil {
		_ = w.Close()
		return
	}
	defer null.Close()
	proc, err := os.StartProcess("/bin/sh", []string{"sh", "-c", watcherScript, "sh", strconv.Itoa(p.Pid)},
		&os.ProcAttr{Files: []*os.File{r, null, null}, Sys: &syscall.SysProcAttr{Setpgid: true}})
	if err != nil {
		_ = w.Close()
		return
	}
	go func() { _, _ = proc.Wait() }()
	watchdog = w
}

// unbindChild tells the watcher that the guard stopped the server itself.
func unbindChild() {
	if watchdog == nil {
		return
	}
	_, _ = watchdog.WriteString("done\n")
	_ = watchdog.Close()
	watchdog = nil
}
