// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package cmd_test

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/infra/docker"
	"github.com/kdeps/kdeps/v3/pkg/parser/expression"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
	"github.com/kdeps/kdeps/v3/pkg/validator"
)

// TestGoldenPath_DockerImageOfANewProject: the image of a kdeps new project
// runs PyBot, shows the kdeps output in docker logs, and its entrypoint passes
// the exit code and docker stop to the command.
func TestGoldenPath_DockerImageOfANewProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the entrypoint is a bash script for a Linux image")
	}
	rootEntryEnv(t)
	t.Setenv("KDEPS_SKIP_BOOTSTRAP", "1")
	t.Setenv("KDEPS_ASSETS_URL", "off")
	require.NoError(t, runRoot(t, "new", "my-agent"))
	dir, err := filepath.Abs("my-agent")
	require.NoError(t, err)
	sv, err := validator.NewSchemaValidator()
	require.NoError(t, err)
	wf, err := yaml.NewParser(sv, expression.NewParser()).ParseWorkflow(filepath.Join(dir, "workflow.yaml"))
	require.NoError(t, err)

	t.Chdir(dir)
	ctxReader, err := (&docker.Builder{BaseOS: "alpine"}).CreateBuildContext(t.Context(), wf, "FROM alpine\n")
	require.NoError(t, err)
	data, err := io.ReadAll(ctxReader)
	require.NoError(t, err)
	files := map[string]string{}
	tr := tar.NewReader(bytes.NewReader(data))
	for hdr, nextErr := tr.Next(); nextErr == nil; hdr, nextErr = tr.Next() {
		raw, _ := io.ReadAll(tr)
		files[hdr.Name] = string(raw)
	}

	assert.Contains(t, files["entrypoint.sh"], `echo "LLM backend: PyBot"`)
	assert.NotContains(t, files["entrypoint.sh"], "No local LLM backend installed")
	assert.Contains(t, files["supervisord.conf"], "stdout_logfile=/dev/stdout")
	assert.Contains(t, files["supervisord.conf"], "[eventlistener:exit_on_fatal]")
	_, kdepsProgram, _ := strings.Cut(files["supervisord.conf"], "[program:kdeps]")
	assert.Contains(t, kdepsProgram, "\nstartretries=1\n", "one retry: the container stops fast")
	assert.Contains(t, kdepsProgram, "\nstartsecs=10\n", "a start that fails after more than a second is still a failed start")

	script := filepath.Join(t.TempDir(), "entrypoint.sh")
	require.NoError(t, os.WriteFile(script, []byte(files["entrypoint.sh"]), 0o755))

	// The exit code of the command is the exit code of the container.
	err = exec.CommandContext(t.Context(), "bash", script, "sh", "-c", "exit 3").Run()
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 3, exitErr.ExitCode())

	// docker stop sends TERM to the entrypoint: it passes it to the command.
	loop := "trap 'exit 0' TERM; while :; do sleep 0.1; done"
	run := exec.CommandContext(t.Context(), "bash", script, "sh", "-c", loop)
	var out bytes.Buffer
	run.Stdout, run.Stderr = &out, &out
	require.NoError(t, run.Start())
	time.Sleep(500 * time.Millisecond)
	require.NoError(t, run.Process.Signal(syscall.SIGTERM))
	done := make(chan error, 1)
	go func() { done <- run.Wait() }()
	select {
	case waitErr := <-done:
		assert.NoError(t, waitErr, out.String())
	case <-time.After(10 * time.Second):
		_ = run.Process.Kill()
		t.Fatal(errors.New("the entrypoint did not stop on TERM"))
	}
	assert.True(t, strings.Contains(out.String(), "LLM backend: PyBot"), out.String())

	// The PyBot image installs no ollama: the Dockerfile asks GitHub only
	// for the kdeps release (an anonymous call per package hit the rate limit).
	origLatest := docker.LatestReleaseTagFunc()
	t.Cleanup(func() { docker.SetLatestReleaseTagFunc(origLatest) })
	var repos []string
	docker.SetLatestReleaseTagFunc(func(_ context.Context, repo string) (string, error) {
		repos = append(repos, repo)
		return "3.24.0", nil
	})
	dockerfile, err := (&docker.Builder{BaseOS: "alpine"}).GenerateDockerfile(t.Context(), wf)
	require.NoError(t, err)
	assert.Equal(t, []string{"kdeps/kdeps"}, repos)
	assert.NotContains(t, dockerfile, "ollama/ollama")
}
