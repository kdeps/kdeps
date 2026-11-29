// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

//go:build windows

package modelguard

import (
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// job holds the server. The guard never closes the handle: Windows closes
// it when the guard exits in any way, and then kills every process in the job.
//
//nolint:gochecknoglobals // one job for the guard process
var job windows.Handle

func childAttr() *syscall.SysProcAttr { return nil }

// bindChild puts the server in a job that kills it when the guard exits.
func bindChild(p *os.Process) {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(h)
		return
	}
	ph, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(p.Pid))
	if err != nil {
		_ = windows.CloseHandle(h)
		return
	}
	defer func() { _ = windows.CloseHandle(ph) }()
	if windows.AssignProcessToJobObject(h, ph) == nil {
		job = h
	}
}

func killChild(p *os.Process) {
	if job != 0 {
		_ = windows.TerminateJobObject(job, 1)
	}
	_ = p.Kill()
}

// unbindChild has nothing to do: the job object closes with the guard.
func unbindChild() {}
