package config

import (
	"cmp"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/spf13/afero"
)

// HealthStatus represents the result of a health check.
type HealthStatus string

const (
	HealthPass HealthStatus = "PASS"
	HealthWarn HealthStatus = "WARN"
	HealthFail HealthStatus = "FAIL"
)

// DI variables — overridable for testing. osGetenv/osUserHomeDir kept
// (no afero equivalent for home dir / env vars). AppFS defined in config.go.

//nolint:gochecknoglobals // test-replaceable
var osGetenv = os.Getenv

//nolint:gochecknoglobals // test-replaceable
var execLookPath = exec.LookPath

//nolint:gochecknoglobals // test-replaceable: the OS the fix commands are for
var runtimeGOOS = runtime.GOOS

// SetEnvCommand is the shell line that sets the environment variable name to
// value: PowerShell on Windows, POSIX sh elsewhere.
func SetEnvCommand(goos, name, value string) string {
	if goos == "windows" {
		return fmt.Sprintf("$env:%s = %q", name, value)
	}
	return fmt.Sprintf("export %s=%q", name, value)
}

// PythonInstallCommand is one command that installs Python 3 on goos. A Mac
// without Homebrew gets it with the developer tools of Apple.
func PythonInstallCommand(goos string) string {
	switch goos {
	case "windows":
		return "winget install Python.Python.3.12"
	case "darwin":
		if _, err := execLookPath("brew"); err != nil {
			return AppleToolsInstall
		}
		return "brew install python"
	default:
		return "sudo apt-get install -y python3"
	}
}

const (
	ollamaDialTimeout = 2 * time.Second
	defaultOllamaPort = "11434"
	minKeyMaskLen     = 8
	envWarnThreshold  = 3
)

// HealthCheck represents a single health check result.
type HealthCheck struct {
	Name    string
	Status  HealthStatus
	Message string
	// Fix is one command that fixes a check that did not pass. Empty when
	// the check passed or kdeps knows no single command for it.
	Fix string
}

// DoctorReport holds the results of all health checks.
type DoctorReport struct {
	Checks  []HealthCheck
	Healthy bool
	// Hidden is how many passed checks HidePassed took out of Checks.
	Hidden int
}

type doctorRunner struct {
	checks  []HealthCheck
	healthy bool
}

func (r *doctorRunner) add(name string, status HealthStatus, msg string) {
	r.addFix(name, status, msg, "")
}

// addFix adds a check with the one command that fixes it.
func (r *doctorRunner) addFix(name string, status HealthStatus, msg, fix string) {
	r.checks = append(r.checks, HealthCheck{Name: name, Status: status, Message: msg, Fix: fix})
	if status == HealthFail {
		r.healthy = false
	}
}

// RunDoctor runs all health checks and returns a report.
func RunDoctor(ctx context.Context, cfg *Config) *DoctorReport {
	r := &doctorRunner{healthy: true}
	r.configFile()
	r.configValidation(cfg)
	r.ollama(ctx, cfg)
	r.python(ctx)
	r.appleTools(ctx)
	r.backendKey(cfg)
	r.agents(cfg)
	r.criticalEnv()
	return &DoctorReport{Checks: r.checks, Healthy: r.healthy}
}

// HidePassed takes the checks that passed out of the report and counts them,
// so what needs a person's attention is not one line of fifteen.
func (r *DoctorReport) HidePassed() {
	all := len(r.Checks)
	r.Checks = slices.DeleteFunc(r.Checks, func(c HealthCheck) bool { return c.Status == HealthPass })
	r.Hidden += all - len(r.Checks)
}

// FormatReport formats the doctor report as a human-readable string.
func (r *DoctorReport) FormatReport() string {
	var b strings.Builder
	b.WriteString("kdeps doctor\n")
	b.WriteString("=============\n\n")

	fixes := 0
	for _, c := range r.Checks {
		fmt.Fprintf(&b, "  [%s] %s: %s\n", c.Status, c.Name, c.Message)
		if c.Fix != "" && c.Status != HealthPass {
			fmt.Fprintf(&b, "         fix: %s\n", c.Fix)
			fixes++
		}
	}

	if r.Hidden > 0 {
		fmt.Fprintf(&b, "  %d %s passed (kdeps doctor --verbose lists them)\n", r.Hidden, checksText(r.Hidden))
	}
	b.WriteString("\n")
	b.WriteString(r.overall())
	if fixes > 0 {
		b.WriteString("Run each fix line above, then run kdeps doctor again.\n")
	}
	return b.String()
}

// overall is the last line of the report. A warning is not "healthy" to the
// person who reads it right below, so the line counts what is above it.
func (r *DoctorReport) overall() string {
	fails, warns := 0, 0
	for _, c := range r.Checks {
		switch c.Status {
		case HealthFail:
			fails++
		case HealthWarn:
			warns++
		case HealthPass:
		}
	}
	switch {
	case fails == 0 && !r.Healthy:
		return "Overall: problems to fix (see above)\n"
	case fails > 0:
		return fmt.Sprintf("Overall: %s to fix (the [FAIL] lines above)\n", countText(fails, "problem"))
	case warns > 0:
		return fmt.Sprintf("Overall: kdeps works, with %s (the [WARN] lines above)\n", countText(warns, "warning"))
	default:
		return "Overall: healthy\n"
	}
}

func countText(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func (r *doctorRunner) configFile() {
	path, _ := Path()
	if path == "" {
		r.add("Config file", HealthFail, "cannot determine config path")
		return
	}
	if _, err := AppFS.Stat(path); os.IsNotExist(err) {
		r.addFix("Config file", HealthWarn, path+" not found", "kdeps config --edit")
		return
	}
	if _, err := load(); err != nil {
		r.addFix("Config file", HealthFail, fmt.Sprintf("not readable, so no setting in it applies: %v", err),
			"kdeps config --edit")
		return
	}
	r.add("Config file", HealthPass, path)
}

func (r *doctorRunner) configValidation(cfg *Config) {
	if cfg == nil {
		r.add("Config validation", HealthWarn, "no config loaded")
		return
	}
	warnings := cfg.Validate("")
	if len(warnings) == 0 {
		r.add("Config validation", HealthPass, "no warnings")
		return
	}
	r.addFix("Config validation", HealthWarn,
		fmt.Sprintf("%d warning(s):\n         - %s", len(warnings), strings.Join(warnings, "\n         - ")),
		"kdeps config --edit")
}

func (r *doctorRunner) ollama(ctx context.Context, cfg *Config) {
	backend := effectiveBackend(cfg)
	// No backend set means the file backend: a new project runs on PyBot,
	// so an Ollama that is not running is no problem.
	if backendOrDefault(backend) == fileBackendStr {
		r.add("Ollama", HealthPass, "skipped — default backend is file (llamafile, self-serving)")
		r.modelsDir(cfg)
		return
	}
	if backend != "" && !isLocalBackend(backend) {
		r.add("Ollama", HealthPass, fmt.Sprintf("skipped — backend is %s", backend))
		return
	}

	addr := ollamaDialAddr(cfg)
	dialer := &net.Dialer{Timeout: ollamaDialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		r.addFix("Ollama", HealthWarn, fmt.Sprintf("not reachable at %s — %v", addr, err), "ollama serve")
		return
	}
	_ = conn.Close()
	r.add("Ollama", HealthPass, fmt.Sprintf("reachable at %s", addr))
}
func (r *doctorRunner) modelsDir(cfg *Config) {
	dir := "~/.kdeps/models"
	if cfg != nil && cfg.LLM.ModelsDir != "" {
		dir = cfg.LLM.ModelsDir
	}
	r.add("Models dir", HealthPass, fmt.Sprintf("models directory: %s", dir))
}

func (r *doctorRunner) python(ctx context.Context) {
	if path, err := FindPython(ctx, PythonNames()...); err == nil {
		r.add("Python", HealthPass, path+" available")
		return
	}
	r.addFix("Python", HealthWarn, "no Python 3 that starts is on PATH — python resources and PyBot will fail",
		PythonInstallCommand(runtimeGOOS))
}

func (r *doctorRunner) appleTools(ctx context.Context) {
	if AppleToolsMissing(ctx) {
		r.addFix("Apple tools", HealthWarn,
			"the Command Line Tools of Apple are not installed — local language models need them", AppleToolsInstall)
	}
}

func (r *doctorRunner) backendKey(cfg *Config) {
	if cfg == nil {
		return
	}
	backend := effectiveBackend(cfg)
	if isLocalBackend(backend) {
		r.add("Backend/API key", HealthPass,
			fmt.Sprintf("backend=%s (no API key needed)", backendOrDefault(backend)))
		return
	}

	key := getLLMAPIKey(cfg.LLM, backend)
	if key == "" {
		if p, ok := providerByName(backend); ok {
			key = osGetenv(p.envVar)
		}
	}

	if key != "" {
		r.add("Backend/API key", HealthPass,
			fmt.Sprintf("backend=%s, key=%s", backend, maskAPIKey(key)))
		return
	}
	if OwnServer(cfg, backend) {
		r.add("Backend/API key", HealthPass,
			fmt.Sprintf("backend=%s at %s (no API key set; most own servers need none)",
				backend, cmp.Or(osGetenv(envLLMBaseURL), cfg.LLM.BaseURL)))
		return
	}
	fix := ""
	if p, ok := providerByName(backend); ok && p.envVar != "" {
		fix = SetEnvCommand(runtimeGOOS, p.envVar, "<your key>")
	}
	r.addFix("Backend/API key", HealthWarn,
		fmt.Sprintf("backend=%s but no API key set for %s",
			backend, providerYAMLKey(backend)), fix)
}

func countSubdirs(entries []os.FileInfo) int {
	count := 0
	for _, e := range entries {
		if e.IsDir() {
			count++
		}
	}
	return count
}

func missingEnvVars(vars []string) []string {
	missing := make([]string, 0)
	for _, v := range vars {
		if osGetenv(v) == "" {
			missing = append(missing, v)
		}
	}
	return missing
}

func (r *doctorRunner) agents(cfg *Config) {
	agentsDir, err := AgentsDir(cfg)
	if err != nil {
		r.add("Agents", HealthWarn, fmt.Sprintf("cannot resolve agents dir: %v", err))
		return
	}
	entries, readErr := afero.ReadDir(AppFS, agentsDir)
	if readErr != nil {
		r.add("Agents", HealthPass, fmt.Sprintf("no agents installed (%s)", agentsDir))
		return
	}
	count := countSubdirs(entries)
	if count == 0 {
		r.add("Agents", HealthPass, fmt.Sprintf("no agents installed (%s)", agentsDir))
		return
	}
	r.add("Agents", HealthPass, fmt.Sprintf("%d agent(s) installed (%s)", count, agentsDir))
}

func doctorSpotCheckEnvVars() []string {
	vars := make([]string, 0)
	for _, p := range cloudProviderList() {
		if p.doctorSpotCheck {
			vars = append(vars, p.envVar)
		}
	}
	return vars
}

func doctorCriticalEnvVars() []string {
	critical := []string{EnvOllamaHost, EnvDefaultBackend, EnvLLMModels, "TZ"}
	return append(critical, doctorSpotCheckEnvVars()...)
}

func (r *doctorRunner) criticalEnv() {
	missing := missingEnvVars(doctorCriticalEnvVars())
	switch {
	case len(missing) == 0:
		r.add("Env vars", HealthPass, "all critical vars set")
	case len(missing) <= envWarnThreshold:
		r.add("Env vars", HealthWarn, fmt.Sprintf("missing: %v", missing))
	default:
		r.add("Env vars", HealthPass,
			fmt.Sprintf("%d critical vars not set (config file provides defaults)",
				len(missing)))
	}
}

// effectiveBackend returns the configured LLM backend from config or env.
func effectiveBackend(cfg *Config) string {
	if cfg != nil && cfg.LLM.Backend != "" {
		return cfg.LLM.Backend
	}
	if b := osGetenv("KDEPS_DEFAULT_BACKEND"); b != "" {
		return b
	}
	return ""
}

// ollamaDialAddr resolves the TCP address used to probe Ollama reachability.
func ollamaDialAddr(cfg *Config) string {
	host := ""
	if effectiveBackend(cfg) == ollamaBackendStr {
		host = osGetenv(envLLMBaseURL)
		if host == "" && cfg != nil {
			host = cfg.LLM.BaseURL
		}
	}
	if host == "" {
		host = osGetenv("OLLAMA_HOST")
	}
	if host == "" && cfg != nil {
		host = cfg.LLM.OllamaHost
	}
	if host == "" {
		host = "http://localhost:11434"
	}

	addr, _, _ := strings.Cut(stripURLScheme(host), "/")
	if _, _, err := net.SplitHostPort(addr); err != nil {
		addr = net.JoinHostPort(addr, defaultOllamaPort)
	}
	return addr
}

func stripURLScheme(host string) string {
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimPrefix(host, "https://")
	return host
}

// maskAPIKey returns a partially redacted API key for display.
func maskAPIKey(key string) string {
	if len(key) <= minKeyMaskLen {
		return "****"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

func backendOrDefault(backend string) string {
	if backend == "" {
		return fileBackendStr
	}
	return backend
}

func checksText(n int) string {
	if n == 1 {
		return "check"
	}
	return "checks"
}
