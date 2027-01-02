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
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/api"
	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/config"
	"github.com/kdeps/kdeps/v3/pkg/executor/llm"
	"github.com/kdeps/kdeps/v3/pkg/netenv"
	"github.com/kdeps/kdeps/v3/pkg/nethosts"
	"github.com/kdeps/kdeps/v3/pkg/notices"
	"github.com/kdeps/kdeps/v3/pkg/registry/mirror"
	kupgrade "github.com/kdeps/kdeps/v3/pkg/upgrade"
)

//go:embed doctor_checks.yaml
var doctorChecksYAML []byte

// doctorSystemSpec is doctor_checks.yaml: the limits of the system checks.
type doctorSystemSpec struct {
	Disk struct {
		MinFreeMB uint64 `yaml:"min_free_mb"`
	} `yaml:"disk"`
	Port struct {
		Port        int `yaml:"port"`
		Alternative int `yaml:"alternative"`
	} `yaml:"port"`
	RAM struct {
		MinTotalMB uint64 `yaml:"min_total_mb"`
	} `yaml:"ram"`
	Network struct {
		Host      string `yaml:"host"`
		ModelHost string `yaml:"model_host"`
		Timeout   string `yaml:"timeout"`
	} `yaml:"network"`
}

func parseDoctorSystemSpec(data []byte) (doctorSystemSpec, error) {
	var s doctorSystemSpec
	if err := yaml.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("doctor checks: %w", err)
	}
	if s.Disk.MinFreeMB == 0 || s.Port.Port == 0 || s.Port.Alternative == 0 ||
		s.RAM.MinTotalMB == 0 || s.Network.Host == "" || s.Network.ModelHost == "" {
		return s, errors.New("doctor checks: disk, port, ram and network need a value")
	}
	return s, nil
}

// doctorProbe is what the system checks read from this computer. Tests
// replace its functions.
type doctorProbe struct {
	home     func() (string, error)
	freeDisk func(dir string) uint64
	totalRAM func() uint64
	portFree func(port int) bool
	// portAgent is the running kdeps agent on port, or nil.
	portAgent  func(port int) *api.Endpoint
	lookPython func(ctx context.Context) bool
	// ownPython reports whether kdeps has a Python for PyBot on this system,
	// and whether it is downloaded.
	ownPython func(modelsDir string) (bool, bool)
	dial      func(ctx context.Context, host string, timeout time.Duration) error
	// newerKdeps looks for a newer release; false means no answer.
	newerKdeps func(ctx context.Context) (kupgrade.CheckResult, bool)
	getenv     func(string) string
	goos       string
}

// newDoctorProbe is the probe of this computer that doctor checks.
func newDoctorProbe(ctx context.Context) doctorProbe {
	return doctorProbe{
		home:     os.UserHomeDir,
		freeDisk: freeDiskBytes,
		totalRAM: totalMemoryBytes,
		portFree: func(port int) bool {
			addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
			ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
			if err != nil {
				return false
			}
			_ = ln.Close()
			return true
		},
		portAgent: func(port int) *api.Endpoint { return agentOnPort(ctx, port) },
		lookPython: func(ctx context.Context) bool {
			_, err := config.FindPython(ctx, config.PythonNames()...)
			return err == nil
		},
		ownPython: llm.PybotPython,
		dial: func(ctx context.Context, host string, timeout time.Duration) error {
			// A request, as a download makes it: through the proxy, and with the
			// certificate of the server. Each answer says that the host is there.
			req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+host, nil)
			if err != nil {
				return err
			}
			client := &http.Client{Timeout: timeout, Transport: nethosts.Own{},
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			resp, err := client.Do(req)
			if err != nil {
				return err
			}
			return resp.Body.Close()
		},
		newerKdeps: lookForKdeps,
		getenv:     os.Getenv,
		goos:       runtime.GOOS,
	}
}

// doctorSystemChecks runs the disk, RAM, port, PyBot and network checks.
func doctorSystemChecks(ctx context.Context, p doctorProbe) []config.HealthCheck {
	spec, err := parseDoctorSystemSpec(doctorChecksYAML)
	if err != nil {
		return []config.HealthCheck{{Name: "System checks", Status: config.HealthWarn, Message: err.Error()}}
	}
	home, _ := p.home()
	kdepsDir := filepath.Join(home, ".kdeps")
	modelsDir := filepath.Join(kdepsDir, "models")
	if d := p.getenv("KDEPS_MODELS_DIR"); d != "" {
		modelsDir = d
	}
	pybotReady := pybotDownloaded(modelsDir)
	checks := []config.HealthCheck{
		diskCheck(spec, p, modelsDir),
		ramCheck(spec, p),
		portCheck(spec, p),
		pybotCheck(ctx, p, modelsDir, pybotReady),
		networkCheck(ctx, spec, p, pybotReady),
	}
	if c, ok := modelHostCheck(ctx, spec, p); ok {
		checks = append(checks, c)
	}
	if c, ok := versionCheck(ctx, p); ok {
		checks = append(checks, c)
	}
	return checks
}

// versionCheck says if there is a newer kdeps. ok is false with no answer:
// the network check reports that.
func versionCheck(ctx context.Context, p doctorProbe) (config.HealthCheck, bool) {
	c := config.HealthCheck{Name: "Version"}
	result, ok := p.newerKdeps(ctx)
	switch {
	case !ok:
		return c, false
	case result.Available:
		c.Status = config.HealthWarn
		c.Message = fmt.Sprintf("this is kdeps %s, and the newest release is %s", result.Current, result.Latest)
		c.Fix = "kdeps upgrade --self"
	default:
		c.Status, c.Message = config.HealthPass, noUpgradeLine(result, false)
	}
	return c, true
}

func diskCheck(spec doctorSystemSpec, p doctorProbe, modelsDir string) config.HealthCheck {
	free := p.freeDisk(existingParent(modelsDir))
	c := config.HealthCheck{Name: "Disk"}
	switch {
	case free == 0:
		c.Status, c.Message = config.HealthPass, "free space not checked on this OS"
	case free < spec.Disk.MinFreeMB<<20:
		c.Status = config.HealthWarn
		c.Message = fmt.Sprintf("%s free at %s, want %d MB or more", gb(free), modelsDir, spec.Disk.MinFreeMB)
		c.Fix = "kdeps clean"
	default:
		c.Status, c.Message = config.HealthPass, fmt.Sprintf("%s free at %s", gb(free), modelsDir)
	}
	return c
}

func ramCheck(spec doctorSystemSpec, p doctorProbe) config.HealthCheck {
	total := p.totalRAM()
	c := config.HealthCheck{Name: "RAM"}
	switch {
	case total == 0:
		c.Status, c.Message = config.HealthPass, "not checked on this OS"
	case total < spec.RAM.MinTotalMB<<20:
		c.Status = config.HealthWarn
		c.Message = fmt.Sprintf("%s total, a local language model wants %d MB or more", gb(total), spec.RAM.MinTotalMB)
		c.Fix = "stick with pybot (the default) or a smaller model: kdeps model"
	default:
		c.Status, c.Message = config.HealthPass, gb(total)+" total"
	}
	return c
}

func portCheck(spec doctorSystemSpec, p doctorProbe) config.HealthCheck {
	port := spec.Port.Port
	if p.portFree(port) {
		return config.HealthCheck{Name: "Port", Status: config.HealthPass, Message: fmt.Sprintf("%d is free", port)}
	}
	if holder := p.portAgent(port); holder != nil {
		return config.HealthCheck{
			Name:    "Port",
			Status:  config.HealthPass,
			Message: fmt.Sprintf("%d is used by your agent %s (kdeps running)", port, agentName(*holder)),
		}
	}
	return config.HealthCheck{
		Name:    "Port",
		Status:  config.HealthWarn,
		Message: fmt.Sprintf("%d is in use: kdeps run cannot serve on it", port),
		Fix:     fmt.Sprintf("kdeps run --port %d", spec.Port.Alternative),
	}
}

func pybotCheck(ctx context.Context, p doctorProbe, modelsDir string, ready bool) config.HealthCheck {
	c := config.HealthCheck{Name: "PyBot"}
	python := p.lookPython(ctx)
	download := false // kdeps downloads a Python for PyBot
	if !python {
		available, downloaded := p.ownPython(modelsDir)
		python = downloaded
		download = available && !downloaded && p.getenv("KDEPS_OFFLINE_MODE") != "true"
	}
	switch {
	case download:
		c.Status = config.HealthPass
		c.Message = "no Python 3 on PATH: the next kdeps run downloads one for PyBot"
	case !python:
		c.Status = config.HealthFail
		c.Message = "needs python3 on PATH: a new project runs on PyBot"
		c.Fix = config.PythonInstallCommand(p.goos)
	case ready:
		c.Status, c.Message = config.HealthPass, "downloaded to "+modelsDir
	default:
		c.Status, c.Message = config.HealthPass, "not downloaded yet: the first kdeps run downloads it"
	}
	return c
}

func networkCheck(ctx context.Context, spec doctorSystemSpec, p doctorProbe, pybotReady bool) config.HealthCheck {
	c := config.HealthCheck{Name: "Network"}
	if p.getenv("KDEPS_OFFLINE_MODE") == "true" {
		c.Status, c.Message = config.HealthPass, "skipped: KDEPS_OFFLINE_MODE is true"
		return c
	}
	if loc := p.getenv(mirror.Env); loc != "" {
		return mirrorCheck(ctx, loc)
	}
	if dialErr := p.dial(ctx, spec.Network.Host, networkTimeout(spec)); dialErr != nil {
		c.Status = config.HealthWarn
		c.Message = cannotReach(spec.Network.Host, dialErr)
		switch advice := netenv.Advice(dialErr); {
		case advice != "":
			c.Fix = advice
		case pybotReady:
			c.Fix = config.SetEnvCommand(p.goos, "KDEPS_OFFLINE_MODE", "true")
		case netenv.ProxyHost() != "":
			c.Fix = notices.Text("network.proxy", "proxy", netenv.ProxyHost())
		default:
			c.Fix = notices.Text("network.no_proxy_set")
		}
		return c
	}
	c.Status, c.Message = config.HealthPass, "reached "+spec.Network.Host
	if proxy := netenv.ProxyHost(); proxy != "" {
		c.Message += " through the proxy " + proxy
	}
	return c
}

// cannotReach is the message of a host that gave no answer. When the fix line
// names the cause (a proxy or a certificate of a company), the message has no
// cause of its own. Otherwise it has the cause without the request that Go
// puts before it (Head "https://HOST:443": ...).
func cannotReach(host string, err error) string {
	if netenv.Advice(err) != "" {
		return "cannot reach " + host
	}
	var reqErr *url.Error
	if errors.As(err, &reqErr) && reqErr.Err != nil {
		err = reqErr.Err
	}
	return fmt.Sprintf("cannot reach %s: %v", host, err)
}

// networkFallbackTimeout is the time a host gets to answer when
// doctor_checks.yaml gives none.
const networkFallbackTimeout = 3 * time.Second

func networkTimeout(spec doctorSystemSpec) time.Duration {
	timeout, err := time.ParseDuration(spec.Network.Timeout)
	if err != nil || timeout <= 0 {
		return networkFallbackTimeout
	}
	return timeout
}

// modelHostCheck checks the host that local language models download from.
// It is a check of its own: a network can let the host of PyBot through and
// refuse this one, and then only kdeps model NAME and the first kdeps run of
// a local language model fail. ok is false when the check does not apply:
// offline mode, or a mirror (the network check reports it).
func modelHostCheck(ctx context.Context, spec doctorSystemSpec, p doctorProbe) (config.HealthCheck, bool) {
	c := config.HealthCheck{Name: "Model downloads"}
	if p.getenv("KDEPS_OFFLINE_MODE") == "true" || p.getenv(mirror.Env) != "" {
		return c, false
	}
	host := spec.Network.ModelHost
	dialErr := p.dial(ctx, host, networkTimeout(spec))
	if dialErr == nil {
		c.Status, c.Message = config.HealthPass, "reached "+host
		return c, true
	}
	c.Status = config.HealthWarn
	c.Message = cannotReach(host, dialErr) + ". " + notices.Text("doctor.model_host")
	switch advice := netenv.Advice(dialErr); {
	case advice != "":
		c.Fix = advice
	case netenv.ProxyHost() != "":
		c.Fix = notices.Text("network.proxy", "proxy", netenv.ProxyHost())
	default:
		c.Fix = notices.Text("network.no_proxy_set")
	}
	return c, true
}

// mirrorCheck is the network check of a computer that installs from a
// KDEPS_REGISTRY_MIRROR mirror: it needs the mirror, not the internet.
func mirrorCheck(ctx context.Context, loc string) config.HealthCheck {
	c := config.HealthCheck{Name: "Network"}
	url := mirror.BaseOf(loc) + "/" + mirror.AssetsDir + "/" + assets.IndexFile
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err == nil {
		var resp *http.Response
		client := &http.Client{Timeout: mirrorCheckTimeout, Transport: mirror.Transport{}}
		if resp, err = client.Do(req); err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				err = fmt.Errorf("%s: %s", url, resp.Status)
			}
		}
	}
	if err != nil {
		c.Status, c.Message = config.HealthWarn, fmt.Sprintf("%s has no mirror: %v", mirror.Env, err)
		c.Fix = "kdeps mirror DIR, on a computer with the internet"
		return c
	}
	c.Status, c.Message = config.HealthPass, "reads from the mirror "+loc
	return c
}

// mirrorCheckTimeout bounds the request to the mirror.
const mirrorCheckTimeout = 5 * time.Second

// pybotDownloaded reports whether a PyBot folder in modelsDir was extracted
// in full. It reads only the folder, not the models asset.
func pybotDownloaded(modelsDir string) bool {
	matches, _ := filepath.Glob(filepath.Join(modelsDir, "pybot-*", llm.PybotComplete))
	return len(matches) > 0
}
