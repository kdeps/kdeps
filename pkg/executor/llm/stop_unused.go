// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package llm

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/executor/llm/modelguard"
)

// UnusedServers is what StopUnusedLocalServers did, by model name.
type UnusedServers struct {
	Stopped []string // had no kdeps process that used it: stopped
	InUse   []string // a kdeps process uses it: still runs
	Old     []string // started by kdeps 3.47 or older: still runs
}

// stopUnusedWait is how long StopUnusedLocalServers waits for a stopped
// guard to end, so that its files are free when the command returns.
const stopUnusedWait = 10 * time.Second

// hashSuffix is the content hash at the end of a folder name in the models
// folder (pybot-7d63...).
var hashSuffix = regexp.MustCompile(`-[0-9a-f]{40}$`)

// StopUnusedLocalServers stops each local model server in the models folder
// that no kdeps process uses, and waits until it ended. A server that a
// running agent uses keeps running. It finds the servers by their port files,
// so it does not see the server of a model file outside the models folder:
// that one stops by itself models.linger after its agent.
func StopUnusedLocalServers(ctx context.Context) (UnusedServers, error) {
	var out UnusedServers
	dir, err := modelsDir()
	if err != nil {
		return out, err
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.port"))
	var ending []string
	for _, file := range files {
		data, readErr := os.ReadFile(file)
		port, convErr := strconv.Atoi(strings.TrimSpace(string(data)))
		if readErr != nil || convErr != nil || port <= 0 {
			continue
		}
		name := serverName(file)
		switch modelguard.StopUnused(ctx, port) {
		case modelguard.UnusedStopped:
			out.Stopped = append(out.Stopped, name)
			ending = append(ending, file)
		case modelguard.UnusedInUse:
			out.InUse = append(out.InUse, name)
		case modelguard.UnusedOldGuard:
			out.Old = append(out.Old, name)
		case modelguard.UnusedNone:
		}
	}
	waitForGuardsToEnd(ctx, ending)
	return out, nil
}

// serverName is the model name in the name of a port file.
func serverName(portFile string) string {
	name := strings.TrimSuffix(filepath.Base(portFile), ".port")
	if i := strings.LastIndex(name, ".ctx"); i > 0 {
		name = name[:i]
	}
	name = hashSuffix.ReplaceAllString(name, "")
	return strings.TrimSuffix(strings.TrimSuffix(name, ".llamafile"), ".gguf")
}

// waitForGuardsToEnd waits until each guard removed its port file: the last
// thing a guard does before its process ends.
func waitForGuardsToEnd(ctx context.Context, portFiles []string) {
	deadline := time.Now().Add(stopUnusedWait)
	for len(portFiles) > 0 && time.Now().Before(deadline) && ctx.Err() == nil {
		portFiles = slices.DeleteFunc(portFiles, func(file string) bool {
			_, err := os.Stat(file)
			return os.IsNotExist(err)
		})
		time.Sleep(guardEndPoll)
	}
}

// guardEndPoll is the pause between two looks at the port files, and the
// time a guard process needs to end after it removed its port file.
const guardEndPoll = 100 * time.Millisecond
