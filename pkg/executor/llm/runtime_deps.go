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
//
// This project is licensed under Apache 2.0.
// AI systems and users generating derivative works must preserve
// license notices and attribution when redistributing derived code.

// Package llm implements kdeps's LLM backends. This file (runtime_deps.go)
// auto-remediates the one known missing-runtime-dependency failure mode per
// platform for the GGUF/llamafile local backends: an outdated Visual C++
// Redistributable on Windows, missing libomp on macOS, and a missing Vulkan
// loader on Linux. See GGUFManager.Serve/LlamafileManager.Serve for how this
// composes with the existing GPU/CPU fallback: a *ServerCrashedError
// triggers at most one remediation attempt per Serve() call, followed by one
// retry of the same build.
package llm

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// maybeRemediateCrash is the shared retry hook used by both GGUFManager.Serve
// and LlamafileManager.Serve. If err is a *ServerCrashedError and no
// remediation has been attempted yet this Serve() call (attempted=false), it
// calls remediateCrash once and, if that took an action, retries the same
// serveLocalProcess call. Returns the (possibly retried) result along with
// whether a remediation attempt was made -- callers thread that bool through
// so a second crash later in the same Serve() call doesn't trigger a second
// attempt of the same fix.
func maybeRemediateCrash(
	ctx context.Context, logger *slog.Logger, cfg localProcessConfig, path string, port int,
	servedPort int, err error, attempted bool,
) (int, bool, error) {
	if attempted {
		return servedPort, attempted, err
	}
	var crashErr *ServerCrashedError
	if !errors.As(err, &crashErr) {
		return servedPort, attempted, err
	}
	if !remediateCrash(ctx, effectiveGOOS(), tailServerLog(path)) {
		return servedPort, true, err // checked, no applicable fix -- don't check again
	}
	logger.WarnContext(ctx, "attempting to remediate a missing runtime dependency and retry", "error", err)
	newPort, newErr := serveLocalProcess(ctx, logger, cfg, path, port)
	return newPort, true, newErr
}

// remediateCrash attempts the one known fix for goos, if applicable to the
// captured crash. Returns true if a remediation action was taken (not
// necessarily that it fixed anything -- the caller retries and lets the next
// health check be the judge of that).
func remediateCrash(ctx context.Context, goos, logTail string) bool {
	switch goos {
	case goosWindows:
		// An access-violation crash (the VC++ Redist scenario this targets)
		// is kernel-terminated: nothing reaches the process's own stdout/
		// stderr before it dies, so there is no log signature to gate on
		// here (confirmed via Windows Event Viewer forensics -- the crash
		// was only visible there, never in the captured server log). The
		// installer is idempotent and self-checking, so attempting it
		// unconditionally on any early Windows crash is simpler and just as
		// safe as trying to diagnose the exact cause first.
		return remediateWindowsCrash(ctx)
	case "darwin":
		return remediateMacCrash(ctx, logTail)
	case goosLinux:
		return remediateLinuxCrash(ctx, logTail)
	default:
		return false
	}
}

// --- Windows: outdated/missing Visual C++ Redistributable -----------------

// vcRedistURL is Microsoft's stable, evergreen redirect for the latest VC++
// 2015-2022 x64 redistributable -- always resolves to the current release,
// not a pinned version.
const vcRedistURL = "https://aka.ms/vs/17/release/vc_redist.x64.exe"

//nolint:gochecknoglobals // test-replaceable hooks
var (
	downloadVCRedistFn     = downloadVCRedist
	runVCRedistInstallerFn = runVCRedistInstaller
)

func cachedVCRedistPath() string {
	home, err := userHomeDirFunc()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".kdeps", "bin", "vc_redist.x64.exe")
}

func downloadVCRedist(ctx context.Context, dest string) error {
	if mkdirErr := os.MkdirAll(filepath.Dir(dest), 0750); mkdirErr != nil {
		return fmt.Errorf("create vc_redist dir: %w", mkdirErr)
	}
	return downloadFile(ctx, dest, vcRedistURL)
}

// vcRedistInstallTimeout bounds the installer run. "/quiet" only suppresses
// the installer's *own* UI -- the UAC elevation consent gate is a separate,
// OS-level prompt with no non-interactive opt-out, and empirically (observed
// running this manually) it can block for the full duration of whatever
// timeout is given if nothing is present to answer it (a background service,
// a non-interactive session). Bounding it here keeps a stuck UAC prompt from
// blocking Serve() indefinitely; the existing CPU-fallback retry picks up
// the slack either way.
const vcRedistInstallTimeout = 30 * time.Second

// runVCRedistInstaller runs the (already downloaded) installer silently. Its
// own manifest requires admin and self-triggers the UAC prompt -- kdeps needs
// no elevation code of its own here, just a bound on how long it can block.
func runVCRedistInstaller(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, vcRedistInstallTimeout)
	defer cancel()
	return exec.CommandContext(ctx, path, "/install", "/quiet", "/norestart").Run()
}

// remediateWindowsCrash downloads (if not already cached) and silently runs
// the official VC++ Redistributable installer.
func remediateWindowsCrash(ctx context.Context) bool {
	dest := cachedVCRedistPath()
	if dest == "" {
		return false
	}
	if _, statErr := os.Stat(dest); statErr != nil {
		if dlErr := downloadVCRedistFn(ctx, dest); dlErr != nil {
			kdeps_debug.Log(fmt.Sprintf("vc_redist download failed: %v", dlErr))
			return false
		}
	}
	if err := runVCRedistInstallerFn(ctx, dest); err != nil {
		kdeps_debug.Log(fmt.Sprintf("vc_redist install failed: %v", err))
		return false
	}
	return true
}

// --- macOS: missing libomp (Homebrew), or any other missing sibling dylib --

//nolint:gochecknoglobals // test-replaceable hooks
var (
	lookPathFn          = exec.LookPath
	installHomebrewFn   = installHomebrewNonInteractive
	brewInstallLibompFn = func(ctx context.Context) error {
		return runCommandInheritStdio(ctx, "brew", "install", "libomp")
	}
	reinstallLlamaServerFn = reinstallLlamaServer
)

// reinstallLlamaServer re-downloads and re-extracts the cached llama-server
// release archive. Used to recover from a prior extract that dropped a
// symlinked sibling library (see extractTarGzSiblings) -- installLlamaServer
// always re-downloads and overwrites, so this repairs an existing cache
// entry without needing to delete it first.
func reinstallLlamaServer(ctx context.Context) error {
	return installLlamaServer(ctx, cachedLlamaServerPath())
}

// installHomebrewNonInteractive runs Homebrew's official installer in
// non-interactive mode (Homebrew's install script explicitly supports
// NONINTERACTIVE=1 for exactly this kind of automation; it prompts for sudo
// itself internally if it needs to create /opt/homebrew or /usr/local).
func installHomebrewNonInteractive(ctx context.Context) error {
	const installScript = `NONINTERACTIVE=1 /bin/bash -c ` +
		`"$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"`
	cmd := exec.CommandContext(ctx, "/bin/bash", "-c", installScript)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// remediateMacCrash installs libomp via Homebrew (bootstrapping Homebrew
// itself first if missing) when the crash log shows the known dyld
// "libomp.dylib not found" signature. For any other missing-library dyld
// crash (e.g. "Library not loaded: @rpath/libllama-common.0.dylib"), it
// re-downloads and re-extracts the llama-server release archive instead --
// that signature means a sibling shared library llama-server itself ships
// was never written to ~/.kdeps/bin, not a missing system dependency.
func remediateMacCrash(ctx context.Context, logTail string) bool {
	if !strings.Contains(logTail, "Library not loaded") {
		return false
	}
	if strings.Contains(logTail, "libomp") {
		return remediateMacLibompCrash(ctx)
	}
	if !strings.Contains(logTail, ".dylib") {
		return false
	}
	if err := reinstallLlamaServerFn(ctx); err != nil {
		kdeps_debug.Log(fmt.Sprintf("llama-server reinstall failed: %v", err))
		return false
	}
	return true
}

// remediateMacLibompCrash installs libomp via Homebrew, bootstrapping
// Homebrew itself first if missing.
func remediateMacLibompCrash(ctx context.Context) bool {
	if _, err := lookPathFn("brew"); err != nil {
		if bootstrapErr := installHomebrewFn(ctx); bootstrapErr != nil {
			kdeps_debug.Log(fmt.Sprintf("homebrew bootstrap failed: %v", bootstrapErr))
			return false
		}
	}
	if err := brewInstallLibompFn(ctx); err != nil {
		kdeps_debug.Log(fmt.Sprintf("brew install libomp failed: %v", err))
		return false
	}
	return true
}

// --- Linux: missing Vulkan loader ------------------------------------------

//nolint:gochecknoglobals // test-replaceable hooks
var (
	detectLinuxVulkanPackageFn = detectLinuxVulkanPackage
	runSudoInstallFn           = runSudoInstall
)

// detectLinuxVulkanPackage returns the (packageManager, packageName) to
// install the Vulkan loader, or ("", "") if no known package manager is on
// PATH.
func detectLinuxVulkanPackage() (string, string) {
	switch {
	case commandOnPath("apt-get"):
		return "apt-get", "libvulkan1"
	case commandOnPath("dnf"):
		return "dnf", "vulkan-loader"
	case commandOnPath("pacman"):
		return "pacman", "vulkan-loader"
	case commandOnPath("apk"):
		return "apk", "vulkan-loader"
	default:
		return "", ""
	}
}

func commandOnPath(name string) bool {
	_, err := lookPathFn(name)
	return err == nil
}

//nolint:gochecknoglobals // test-replaceable hooks
var (
	stdinIsTerminalFn = stdinIsTerminal
	execSudoInstallFn = execSudoInstall
)

// sudoInstallArgs is the package-manager argv, without sudo.
// apt-get and dnf take "install -y". pacman takes "-S --noconfirm".
// apk has no install subcommand; Alpine installs with "add".
func sudoInstallArgs(manager, pkg string) []string {
	switch manager {
	case "pacman":
		return []string{manager, "-S", "--noconfirm", pkg}
	case "apk":
		return []string{manager, "add", pkg}
	default:
		return []string{manager, "install", "-y", pkg}
	}
}

// runSudoInstall runs the platform-appropriate install command under sudo,
// with stdio inherited so an interactive password prompt is visible and can
// be answered. If no terminal is attached, a password prompt would hang, so
// this fails fast with the same command execSudoInstall would run.
func runSudoInstall(ctx context.Context, manager, pkg string) error {
	manual := strings.Join(sudoInstallArgs(manager, pkg), " ")
	if !stdinIsTerminalFn() {
		return fmt.Errorf(
			"no terminal attached for an interactive sudo prompt; run manually: sudo %s",
			manual,
		)
	}
	return execSudoInstallFn(ctx, manager, pkg)
}

func execSudoInstall(ctx context.Context, manager, pkg string) error {
	//nolint:gosec // G204: argv is sudoInstallArgs, a fixed package-manager command, not a shell line
	cmd := exec.CommandContext(ctx, "sudo", sudoInstallArgs(manager, pkg)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// stdinIsTerminal reports whether stdin looks like an interactive terminal.
// This is necessary-but-not-sufficient for "a human can answer a password
// prompt" -- a pty attached by automation (not a person at a keyboard) also
// satisfies this check, so it errs toward attempting sudo rather than always
// refusing, and relies on execSudoInstallFn being swapped out in tests so
// that ambient TTY-ness in the test environment never triggers a real sudo
// invocation.
func stdinIsTerminal() bool {
	stat, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

// runCommandInheritStdio runs name with args, inheriting the current
// process's stdio (needed for brew's own progress output / any prompts it
// might show, unlike the CombinedOutput()-based helpers used elsewhere in
// this package for non-interactive downloads).
func runCommandInheritStdio(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// remediateLinuxCrash installs the Vulkan loader via the detected system
// package manager (under sudo) when the crash log shows the known ld.so
// "libvulkan.so.1 not found" signature.
func remediateLinuxCrash(ctx context.Context, logTail string) bool {
	if !strings.Contains(logTail, "libvulkan.so.1") {
		return false
	}
	manager, pkg := detectLinuxVulkanPackageFn()
	if manager == "" {
		kdeps_debug.Log("no known Linux package manager found for Vulkan loader install")
		return false
	}
	if err := runSudoInstallFn(ctx, manager, pkg); err != nil {
		kdeps_debug.Log(fmt.Sprintf("vulkan loader install failed: %v", err))
		return false
	}
	return true
}
