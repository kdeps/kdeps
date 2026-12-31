//go:build !windows

package api

import "os/exec"

func tmpGroupState(_ *exec.Cmd) string { return "" }
