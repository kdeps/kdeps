// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/netenv"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/registry/mirror"
	kupgrade "github.com/kdeps/kdeps/v3/pkg/upgrade"
)

// healthyProbe is a computer where every system check passes.
func healthyProbe(t *testing.T) doctorProbe {
	t.Helper()
	for _, name := range netenv.ProxyVars() {
		t.Setenv(name, "")
	}
	home := t.TempDir()
	return doctorProbe{
		home:       func() (string, error) { return home, nil },
		freeDisk:   func(string) uint64 { return 100 << 30 },
		totalRAM:   func() uint64 { return 16 << 30 },
		portFree:   func(int) bool { return true },
		portAgent:  func(int) *api.Endpoint { return nil },
		lookPython: func(context.Context) bool { return true },
		ownPython:  func(string) (bool, bool) { return false, false },
		dial:       func(context.Context, string, time.Duration) error { return nil },
		newerKdeps: func(context.Context) (kupgrade.CheckResult, bool) {
			return kupgrade.CheckResult{Current: "3.48.0", Latest: "3.48.0"}, true
		},
		getenv: func(string) string { return "" },
		goos:   "linux",
	}
}

func checkNamed(t *testing.T, checks []config.HealthCheck, name string) config.HealthCheck {
	t.Helper()
	for _, c := range checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("no %s check in %+v", name, checks)
	return config.HealthCheck{}
}

func TestDoctorSystemChecks_AllPass(t *testing.T) {
	checks := doctorSystemChecks(context.Background(), healthyProbe(t))
	require.Len(t, checks, 7)
	for _, c := range checks {
		assert.Equal(t, config.HealthPass, c.Status, c.Name)
		assert.Empty(t, c.Fix, c.Name)
	}
	assert.Contains(t, checkNamed(t, checks, "PyBot").Message, "the first kdeps run downloads it")
}

func TestDoctorSystemChecks_AnAgentHasThePort(t *testing.T) {
	p := healthyProbe(t)
	p.portFree = func(int) bool { return false }
	p.portAgent = func(int) *api.Endpoint { return &api.Endpoint{Name: "shop"} }
	c := checkNamed(t, doctorSystemChecks(context.Background(), p), "Port")
	assert.Equal(t, config.HealthPass, c.Status)
	assert.Contains(t, c.Message, "your agent shop")
}

func TestDoctorSystemChecks_EachFailurePrintsOneFix(t *testing.T) {
	tests := []struct {
		name   string
		check  string
		status config.HealthStatus
		change func(*doctorProbe)
		fix    string
	}{
		{"low disk", "Disk", config.HealthWarn,
			func(p *doctorProbe) { p.freeDisk = func(string) uint64 { return 100 << 20 } }, "kdeps clean"},
		{"low RAM", "RAM", config.HealthWarn,
			func(p *doctorProbe) { p.totalRAM = func() uint64 { return 2 << 30 } }, "stick with pybot"},
		{"busy port", "Port", config.HealthWarn,
			func(p *doctorProbe) { p.portFree = func(int) bool { return false } }, "kdeps run --port 16396"},
		{"no python", "PyBot", config.HealthFail,
			func(p *doctorProbe) { p.lookPython = func(context.Context) bool { return false } },
			"sudo apt-get install -y python3"},
		{"no network", "Network", config.HealthWarn,
			func(p *doctorProbe) {
				p.dial = func(context.Context, string, time.Duration) error { return errors.New("refused") }
			}, "connect to the internet, or behind a proxy: kdeps config --set network.proxy="},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := healthyProbe(t)
			tt.change(&p)
			c := checkNamed(t, doctorSystemChecks(context.Background(), p), tt.check)
			assert.Equal(t, tt.status, c.Status)
			assert.True(t, strings.HasPrefix(c.Fix, tt.fix), "fix %q, want prefix %q", c.Fix, tt.fix)
			assert.NotContains(t, c.Fix, "\n", "one fix command")
		})
	}
}

// No Python on the computer is no problem when kdeps has one for PyBot.
func TestDoctorSystemChecks_PybotBringsItsPython(t *testing.T) {
	p := healthyProbe(t)
	p.lookPython = func(context.Context) bool { return false }
	p.ownPython = func(string) (bool, bool) { return true, false }
	c := checkNamed(t, doctorSystemChecks(context.Background(), p), "PyBot")
	assert.Equal(t, config.HealthPass, c.Status)
	assert.Contains(t, c.Message, "downloads one for PyBot")

	online := p.getenv
	p.getenv = func(name string) string {
		if name == "KDEPS_OFFLINE_MODE" {
			return "true"
		}
		return online(name)
	}
	c = checkNamed(t, doctorSystemChecks(context.Background(), p), "PyBot")
	assert.Equal(t, config.HealthFail, c.Status, "offline mode downloads nothing")

	p.ownPython = func(string) (bool, bool) { return true, true }
	c = checkNamed(t, doctorSystemChecks(context.Background(), p), "PyBot")
	assert.Equal(t, config.HealthPass, c.Status, "already downloaded")
}

func TestDoctorSystemChecks_WindowsFixes(t *testing.T) {
	p := healthyProbe(t)
	p.goos = "windows"
	p.lookPython = func(context.Context) bool { return false }
	p.freeDisk = func(string) uint64 { return 1 }
	p.dial = func(context.Context, string, time.Duration) error { return errors.New("refused") }
	checks := doctorSystemChecks(context.Background(), p)
	assert.Equal(t, "winget install Python.Python.3.12", checkNamed(t, checks, "PyBot").Fix)
	assert.Contains(t, checkNamed(t, checks, "Disk").Fix, "kdeps clean")
	assert.Contains(t, checkNamed(t, checks, "Network").Fix, "network.proxy=")
}

func TestDoctorSystemChecks_PybotDownloadedAndOffline(t *testing.T) {
	p := healthyProbe(t)
	home, _ := p.home()
	dir := filepath.Join(home, ".kdeps", "models", "pybot-abc")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, llm.PybotComplete), nil, 0o600))
	p.dial = func(context.Context, string, time.Duration) error { return errors.New("refused") }

	checks := doctorSystemChecks(context.Background(), p)
	assert.Contains(t, checkNamed(t, checks, "PyBot").Message, "downloaded to")
	// PyBot is here, so the fix is to run offline, not to find a proxy.
	assert.Equal(t, `export KDEPS_OFFLINE_MODE="true"`, checkNamed(t, checks, "Network").Fix)

	p.getenv = func(k string) string {
		if k == "KDEPS_OFFLINE_MODE" {
			return "true"
		}
		return ""
	}
	net := checkNamed(t, doctorSystemChecks(context.Background(), p), "Network")
	assert.Equal(t, config.HealthPass, net.Status)
	assert.Contains(t, net.Message, "skipped")
}

func TestDoctorSystemChecks_CompanyNetwork(t *testing.T) {
	p := healthyProbe(t)
	t.Setenv("https_proxy", "http://joe:secret@proxy.example.com:8080")
	t.Setenv("HTTPS_PROXY", "http://joe:secret@proxy.example.com:8080")
	assert.Equal(t, "reached codeload.github.com:443 through the proxy proxy.example.com:8080",
		checkNamed(t, doctorSystemChecks(context.Background(), p), "Network").Message)

	p.dial = func(context.Context, string, time.Duration) error {
		return errors.New("Proxy Authentication Required")
	}
	c := checkNamed(t, doctorSystemChecks(context.Background(), p), "Network")
	assert.Contains(t, c.Fix, "The proxy proxy.example.com:8080 needs a login")
}

func TestDoctorSystemChecks_ModelsDirEnv(t *testing.T) {
	p := healthyProbe(t)
	models := t.TempDir()
	p.getenv = func(k string) string {
		if k == "KDEPS_MODELS_DIR" {
			return models
		}
		return ""
	}
	assert.Contains(t, checkNamed(t, doctorSystemChecks(context.Background(), p), "Disk").Message, models)
}

func TestDoctorSystemChecks_UnknownOSValues(t *testing.T) {
	p := healthyProbe(t)
	p.freeDisk = func(string) uint64 { return 0 }
	p.totalRAM = func() uint64 { return 0 }
	checks := doctorSystemChecks(context.Background(), p)
	assert.Equal(t, config.HealthPass, checkNamed(t, checks, "Disk").Status)
	assert.Equal(t, config.HealthPass, checkNamed(t, checks, "RAM").Status)
}

func TestParseDoctorSystemSpec(t *testing.T) {
	spec, err := parseDoctorSystemSpec(doctorChecksYAML)
	require.NoError(t, err)
	assert.Equal(t, 16395, spec.Port.Port)

	_, err = parseDoctorSystemSpec([]byte("disk: ["))
	require.Error(t, err)
	_, err = parseDoctorSystemSpec([]byte("disk:\n  min_free_mb: 1\n"))
	require.ErrorContains(t, err, "need a value")
}

// TestDoctorFixCommandsResolve runs every kdeps fix command that doctor can
// print through the real command tree: the command and each flag must exist.
func TestDoctorFixCommandsResolve(t *testing.T) {
	p := healthyProbe(t)
	p.freeDisk = func(string) uint64 { return 1 }
	p.totalRAM = func() uint64 { return 1 }
	p.portFree = func(int) bool { return false }
	p.lookPython = func(context.Context) bool { return false }
	p.dial = func(context.Context, string, time.Duration) error { return errors.New("refused") }
	p.newerKdeps = func(context.Context) (kupgrade.CheckResult, bool) {
		return kupgrade.CheckResult{Current: "3.47.0", Latest: "3.48.0", Available: true}, true
	}
	fixes := []string{"kdeps edit", "kdeps doctor"} // config.RunDoctor's fix and the run hint
	for _, c := range doctorSystemChecks(context.Background(), p) {
		require.NotEmpty(t, c.Fix, c.Name)
		fixes = append(fixes, c.Fix)
	}
	kdepsFixes := 0
	for _, fix := range fixes {
		words := strings.Fields(fix)
		if words[0] != "kdeps" {
			continue
		}
		kdepsFixes++
		root := NewRootCmd()
		sub, rest, err := root.Find(words[1:])
		require.NoError(t, err, fix)
		require.NotEqual(t, root, sub, "%q names no command", fix)
		require.NoError(t, sub.ParseFlags(rest), fix)
	}
	assert.GreaterOrEqual(t, kdepsFixes, 3)
}

func TestWithDoctorHint(t *testing.T) {
	assert.NoError(t, withDoctorHint(nil))
	base := errors.New("ollama not found in PATH")
	err := withDoctorHint(base)
	require.ErrorIs(t, err, base)
	assert.Equal(t, "ollama not found in PATH\n\n"+notices.Text("run.doctor_hint"), err.Error())
	// Wrapping twice adds one hint.
	assert.Equal(t, err, withDoctorHint(err))
	assert.Equal(t, 1, strings.Count(withDoctorHint(err).Error(), "kdeps doctor"))
}

func TestRunDoctor_AddsSystemChecks(t *testing.T) {
	orig := doctorSystemChecksFunc
	origCheck := runDoctorCheckFunc
	t.Cleanup(func() { doctorSystemChecksFunc, runDoctorCheckFunc = orig, origCheck })
	runDoctorCheckFunc = func(context.Context, *config.Config) *config.DoctorReport {
		return &config.DoctorReport{Healthy: true}
	}
	doctorSystemChecksFunc = func(context.Context) []config.HealthCheck {
		return []config.HealthCheck{{
			Name: "PyBot", Status: config.HealthFail, Message: "needs python3", Fix: "brew install python",
		}, {Name: "Disk", Status: config.HealthPass, Message: "45 GB free"}}
	}
	var err error
	out := captureStdout(t, func() { err = runDoctor(nil, nil) })
	require.Error(t, err)
	assert.Contains(t, out, "[FAIL] PyBot: needs python3")
	assert.Contains(t, out, "fix: brew install python")
	assert.Contains(t, out, "Run each fix line above, then run kdeps doctor again.")
	assert.NotContains(t, out, "45 GB free")
	assert.Regexp(t, `\n  \d+ checks? passed \(kdeps doctor --verbose lists them\)\n`, out)

	cmd := &cobra.Command{}
	cmd.Flags().Bool("verbose", true, "")
	var all bytes.Buffer
	cmd.SetOut(&all)
	require.Error(t, runDoctor(cmd, nil))
	assert.Contains(t, all.String(), "[PASS] Disk: 45 GB free")
	assert.NotContains(t, all.String(), "passed (")
}

// A network can let the host of PyBot through and refuse the host of the
// local language models. doctor then names that host: it is no "healthy"
// with nothing to read.
func TestDoctorSystemChecks_ModelHost(t *testing.T) {
	p := healthyProbe(t)
	var asked []string
	p.dial = func(_ context.Context, host string, _ time.Duration) error {
		asked = append(asked, host)
		if host == "huggingface.co:443" {
			// As net/http gives it: the request, then the cause.
			return &url.Error{Op: "Head", URL: "https://" + host, Err: errors.New("refused")}
		}
		return nil
	}
	checks := doctorSystemChecks(context.Background(), p)
	assert.Equal(t, []string{"codeload.github.com:443", "huggingface.co:443"}, asked)
	assert.Equal(t, config.HealthPass, checkNamed(t, checks, "Network").Status)
	c := checkNamed(t, checks, "Model downloads")
	assert.Equal(t, config.HealthWarn, c.Status)
	assert.Equal(t, "cannot reach huggingface.co:443: refused. "+notices.Text("doctor.model_host"), c.Message)
	assert.Contains(t, c.Message, "PyBot and cloud models do not need this host")
	assert.Contains(t, c.Fix, "network.proxy=")

	// Behind a proxy that refuses the host, the fix names the proxy.
	t.Setenv("https_proxy", "http://proxy.example.com:8080")
	t.Setenv("HTTPS_PROXY", "http://proxy.example.com:8080")
	c = checkNamed(t, doctorSystemChecks(context.Background(), p), "Model downloads")
	assert.Contains(t, c.Fix, "the proxy proxy.example.com:8080")

	p.dial = func(context.Context, string, time.Duration) error { return nil }
	c = checkNamed(t, doctorSystemChecks(context.Background(), p), "Model downloads")
	assert.Equal(t, config.HealthPass, c.Status)
	assert.Equal(t, "reached huggingface.co:443", c.Message)
}

// Offline mode and a mirror make no download from the model host, so the
// check is not there.
func TestDoctorSystemChecks_ModelHostNotAsked(t *testing.T) {
	for _, name := range []string{"KDEPS_OFFLINE_MODE", mirror.Env} {
		p := healthyProbe(t)
		value := "true"
		if name == mirror.Env {
			value = t.TempDir()
		}
		p.getenv = func(k string) string {
			if k == name {
				return value
			}
			return ""
		}
		p.dial = func(_ context.Context, host string, _ time.Duration) error {
			assert.NotEqual(t, "huggingface.co:443", host)
			return nil
		}
		for _, c := range doctorSystemChecks(context.Background(), p) {
			assert.NotEqual(t, "Model downloads", c.Name, name)
		}
	}
}

func TestNetworkTimeout(t *testing.T) {
	var spec doctorSystemSpec
	assert.Equal(t, networkFallbackTimeout, networkTimeout(spec))
	spec.Network.Timeout = "7s"
	assert.Equal(t, 7*time.Second, networkTimeout(spec))
}
