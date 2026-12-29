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

package executor

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	pythonpkg "github.com/kdeps/kdeps/v3/pkg/infra/python"
)

func TestDetectPackageManager_NoPackageManagerFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	name, checkFn, installFn := detectPackageManager(t.Context())
	assert.Empty(t, name)
	assert.Nil(t, checkFn)
	assert.Nil(t, installFn)
}

func TestInstallOSPackages_NoPackages(t *testing.T) {
	require.NoError(t, installOSPackages(t.Context(), nil))
	require.NoError(t, installOSPackages(t.Context(), []string{}))
}

func TestInstallOSPackages_NoSupportedPackageManager(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := installOSPackages(t.Context(), []string{"curl", "git"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no supported package manager found")
}

func TestRunShellCommand_NonexistentCommand(t *testing.T) {
	err := runShellCommand(t.Context(), "", "nonexistent_command_xyz_123")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "command failed")
}

func TestRunShellCommand_BashShell(t *testing.T) {
	t.Setenv("SHELL", "/bin/bash")
	require.NoError(t, runShellCommand(t.Context(), "", "echo hello"))
}

func TestRunShellCommand_SimpleEcho(t *testing.T) {
	t.Setenv("SHELL", "")
	require.NoError(t, runShellCommand(t.Context(), "", "echo hello"))
}

func TestRunShellCommand_EmptyCommand(t *testing.T) {
	// sh -c "" returns success (exit 0), so this does not error.
	require.NoError(t, runShellCommand(t.Context(), "", ""))
}

func TestCollectPythonPackages_Dedup(t *testing.T) {
	comp := &domain.Component{
		PythonPackages: []string{"requests", "numpy"}, //nolint:staticcheck
	}
	setup := &domain.ComponentSetup{
		PythonPackages: []string{"requests", "pandas"},
	}
	result := collectPythonPackages(comp, setup)
	assert.ElementsMatch(t, []string{"requests", "numpy", "pandas"}, result)
}

func TestCollectPythonPackages_EmptyBoth(t *testing.T) {
	result := collectPythonPackages(&domain.Component{}, &domain.ComponentSetup{})
	assert.Empty(t, result)
}

func TestCollectPythonPackages_DedupWithinLegacy(t *testing.T) {
	comp := &domain.Component{
		PythonPackages: []string{"requests", "requests", "numpy"}, //nolint:staticcheck
	}
	result := collectPythonPackages(comp, &domain.ComponentSetup{})
	assert.ElementsMatch(t, []string{"requests", "numpy"}, result)
}

func TestRunComponentTeardown_NoTeardown(t *testing.T) {
	t.Helper()
	e := &Engine{}
	e.runComponentTeardown(&domain.Component{})
}

func TestRunComponentTeardown_NilCommands(t *testing.T) {
	t.Helper()
	e := &Engine{}
	e.runComponentTeardown(&domain.Component{Teardown: &domain.ComponentTeardown{}})
}

func TestRunComponentTeardown_CommandsRun(t *testing.T) {
	t.Helper()
	e := &Engine{}
	e.ctx = t.Context()
	e.runComponentTeardown(&domain.Component{
		Teardown: &domain.ComponentTeardown{Commands: []string{"echo teardown-test"}},
	})
}

func TestRunComponentTeardown_CommandError(t *testing.T) {
	t.Helper()
	e := &Engine{ctx: t.Context()}
	e.logger = slog.Default()
	e.runComponentTeardown(&domain.Component{
		Teardown: &domain.ComponentTeardown{Commands: []string{"nonexistent_cmd_xyz"}},
	})
}

func TestRunShellCommand_ExitCode(t *testing.T) {
	err := runShellCommand(t.Context(), "", "exit 42")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "command failed")
}

func TestCommandExists_Missing(t *testing.T) {
	assert.False(t, commandExists("nonexistent_command_xyz_123_456"))
}

func TestCommandExists_Present(t *testing.T) {
	assert.True(t, commandExists("sh"))
}

func TestRunComponentSetup_NilSetupNoPythonPkgs(t *testing.T) {
	e := &Engine{ctx: t.Context()}
	e.logger = slog.Default()
	err := e.runComponentSetup(
		&domain.Component{Metadata: domain.ComponentMetadata{Name: "test-comp"}},
		&ExecutionContext{},
	)
	require.NoError(t, err)
}

func TestRunComponentSetup_NoPythonPkgsWithSetupCommands(t *testing.T) {
	e := &Engine{ctx: t.Context()}
	e.logger = slog.Default()
	err := e.runComponentSetup(
		&domain.Component{
			Metadata: domain.ComponentMetadata{Name: "test-comp-setup"},
			Setup:    &domain.ComponentSetup{Commands: []string{"echo setup-ran"}},
		},
		&ExecutionContext{Ctx: t.Context()},
	)
	require.NoError(t, err)
}

func TestRunComponentSetup_CacheHit(t *testing.T) {
	e := &Engine{ctx: t.Context()}
	e.logger = slog.Default()
	comp := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "test-comp-cached"},
		Setup:    &domain.ComponentSetup{Commands: []string{"echo setup-ran"}},
	}
	ctx := new(ExecutionContext)
	ctx.Ctx = t.Context()
	require.NoError(t, e.runComponentSetup(comp, ctx))
	require.NoError(t, e.runComponentSetup(comp, ctx))
}

// Running a component never writes into its folder: no .env or README.md
// appears unless `kdeps component update` is run.
func TestRunComponentSetup_WritesNothingIntoComponentDir(t *testing.T) {
	e := &Engine{ctx: t.Context()}
	e.logger = slog.Default()
	tmpDir := t.TempDir()
	comp := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "test-comp-scaffold"},
		Dir:      tmpDir,
		Setup:    &domain.ComponentSetup{Commands: []string{"true"}},
	}
	ctx := new(ExecutionContext)
	ctx.Ctx = t.Context()
	require.NoError(t, e.runComponentSetup(comp, ctx))
	entries, err := os.ReadDir(tmpDir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestRunCommand_Simple(t *testing.T) {
	require.NoError(t, runCommand(t.Context(), "echo", []string{"hello"}))
}

func TestRunCommand_Error(t *testing.T) {
	err := runCommand(t.Context(), "nonexistent_cmd_xyz_123", []string{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed")
}

func TestInstallComponentPythonPackages_Success(t *testing.T) {
	origUV := pythonpkg.RunUVFunc
	t.Cleanup(func() { pythonpkg.RunUVFunc = origUV })
	pythonpkg.RunUVFunc = func(_ context.Context, _ []string, _ []string) error { return nil }

	orig := pythonManagerFactory
	t.Cleanup(func() { pythonManagerFactory = orig })
	pythonManagerFactory = func(baseDir string) *pythonpkg.Manager {
		return &pythonpkg.Manager{BaseDir: baseDir}
	}
	t.Setenv("HOME", t.TempDir())
	e := &Engine{ctx: t.Context()}
	ctx := &ExecutionContext{
		Ctx: t.Context(),
		Workflow: &domain.Workflow{
			Metadata: domain.WorkflowMetadata{Name: "test"},
			Settings: domain.WorkflowSettings{
				AgentSettings: domain.AgentSettings{
					PythonVersion:  pythonpkg.IOToolsPythonVersion,
					PythonPackages: []string{"requests"},
				},
			},
		},
	}
	_ = e.installComponentPythonPackages([]string{"example-pkg"}, ctx)
}

func TestInstallComponentPythonPackages_DefaultVersion(t *testing.T) {
	origUV := pythonpkg.RunUVFunc
	t.Cleanup(func() { pythonpkg.RunUVFunc = origUV })
	pythonpkg.RunUVFunc = func(_ context.Context, _ []string, _ []string) error { return nil }

	orig := pythonManagerFactory
	t.Cleanup(func() { pythonManagerFactory = orig })
	pythonManagerFactory = func(baseDir string) *pythonpkg.Manager {
		return &pythonpkg.Manager{BaseDir: baseDir}
	}
	t.Setenv("HOME", t.TempDir())
	e := &Engine{ctx: t.Context()}
	ctx := &ExecutionContext{
		Ctx: t.Context(),
		Workflow: &domain.Workflow{
			Metadata: domain.WorkflowMetadata{Name: "test"},
			Settings: domain.WorkflowSettings{
				AgentSettings: domain.AgentSettings{PythonVersion: ""},
			},
		},
	}
	_ = e.installComponentPythonPackages([]string{}, ctx)
}

func TestInstallComponentPythonPackages_WithRequirements(t *testing.T) {
	origUV := pythonpkg.RunUVFunc
	t.Cleanup(func() { pythonpkg.RunUVFunc = origUV })
	pythonpkg.RunUVFunc = func(_ context.Context, _ []string, _ []string) error { return nil }

	orig := pythonManagerFactory
	t.Cleanup(func() { pythonManagerFactory = orig })
	pythonManagerFactory = func(baseDir string) *pythonpkg.Manager {
		return &pythonpkg.Manager{BaseDir: baseDir}
	}
	tmpDir := t.TempDir()
	t.Setenv("HOME", tmpDir)
	reqPath := filepath.Join(tmpDir, "requirements.txt")
	require.NoError(t, os.WriteFile(reqPath, []byte("click\n"), 0644))

	e := &Engine{ctx: t.Context()}
	ctx := &ExecutionContext{
		Ctx: t.Context(),
		Workflow: &domain.Workflow{
			Metadata: domain.WorkflowMetadata{Name: "test"},
			Settings: domain.WorkflowSettings{
				AgentSettings: domain.AgentSettings{
					PythonVersion:    pythonpkg.IOToolsPythonVersion,
					RequirementsFile: reqPath,
				},
			},
		},
	}
	_ = e.installComponentPythonPackages([]string{"requests"}, ctx)
}

// ---------------------------------------------------------------------------
// installComponentPackages paths
// ---------------------------------------------------------------------------

func TestInstallComponentPackages_PythonPackages(t *testing.T) {
	orig := pythonManagerFactory
	t.Cleanup(func() { pythonManagerFactory = orig })
	pythonManagerFactory = func(baseDir string) *pythonpkg.Manager {
		return &pythonpkg.Manager{BaseDir: baseDir}
	}
	t.Setenv("HOME", t.TempDir())

	e := &Engine{ctx: t.Context(), logger: slog.Default()}
	comp := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "test-comp-py"},
	}
	setup := &domain.ComponentSetup{
		PythonPackages: []string{"some-pkg"},
	}
	ctx := &ExecutionContext{
		Ctx: t.Context(),
		Workflow: &domain.Workflow{
			Settings: domain.WorkflowSettings{
				AgentSettings: domain.AgentSettings{
					PythonVersion: pythonpkg.IOToolsPythonVersion,
				},
			},
		},
	}
	// Errors are logged as warnings, does not panic.
	e.installComponentPackages(comp, setup, ctx)
}

func TestInstallComponentPackages_OSPackages(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	tmpDir := t.TempDir()
	apkBin := filepath.Join(tmpDir, "apk")
	require.NoError(t, os.WriteFile(apkBin, []byte("#!/bin/sh\n"+
		"if [ \"$1\" = \"info\" ]; then exit 1; fi\n"+
		"exit 0\n"), 0755))
	t.Setenv("PATH", tmpDir)

	e := &Engine{logger: slog.Default()}
	comp := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "test-comp-os"},
	}
	setup := &domain.ComponentSetup{
		OsPackages: []string{"some-os-pkg"},
	}
	ctx := &ExecutionContext{
		Ctx: t.Context(),
		Workflow: &domain.Workflow{
			Settings: domain.WorkflowSettings{
				AgentSettings: domain.AgentSettings{
					PythonVersion: pythonpkg.IOToolsPythonVersion,
				},
			},
		},
	}
	e.installComponentPackages(comp, setup, ctx)
}

func TestInstallComponentPackages_OSPackagesNoPkgManager(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	e := &Engine{logger: slog.Default()}
	comp := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "test-comp-os-nopm"},
	}
	setup := &domain.ComponentSetup{
		OsPackages: []string{"some-os-pkg"},
	}
	ctx := &ExecutionContext{
		Workflow: &domain.Workflow{
			Settings: domain.WorkflowSettings{
				AgentSettings: domain.AgentSettings{
					PythonVersion: pythonpkg.IOToolsPythonVersion,
				},
			},
		},
	}
	e.installComponentPackages(comp, setup, ctx)
}

// ---------------------------------------------------------------------------
// installOSPackages success paths
// ---------------------------------------------------------------------------

func TestInstallOSPackages_AllInstalled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	tmpDir := t.TempDir()
	apkBin := filepath.Join(tmpDir, "apk")
	// apk info -e exits 0 => package is already installed.
	require.NoError(t, os.WriteFile(apkBin, []byte("#!/bin/sh\n"+
		"case \"$1\" in\n"+
		"  info) [ \"$2\" = \"-e\" ] && exit 0 ;;\n"+
		"  add) [ \"$2\" = \"--no-cache\" ] && exit 0 ;;\n"+
		"esac\n"+
		"exit 1\n"), 0755))
	t.Setenv("PATH", tmpDir+string(os.PathListSeparator)+"/usr/bin:/bin")

	require.NoError(t, installOSPackages(t.Context(), []string{"some-pkg"}))
}

func TestInstallOSPackages_WithAPK(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	tmpDir := t.TempDir()
	apkBin := filepath.Join(tmpDir, "apk")
	content := "#!/bin/sh\n" +
		"if [ \"$1\" = \"info\" ] && [ \"$2\" = \"-e\" ]; then exit 1; fi\n" +
		"if [ \"$1\" = \"add\" ] && [ \"$2\" = \"--no-cache\" ]; then exit 0; fi\n" +
		"exit 1\n"
	require.NoError(t, os.WriteFile(apkBin, []byte(content), 0755))
	t.Setenv("PATH", tmpDir)

	require.NoError(t, installOSPackages(t.Context(), []string{"some-pkg"}))
}

func TestInstallOSPackages_WithAptGet(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	tmpDir := t.TempDir()
	// dpkg -s exits 1 => not installed
	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "dpkg"),
		[]byte("#!/bin/sh\nexit 1\n"), 0755))
	// apt-get update + install succeed
	aptGetContent := "#!/bin/sh\n" +
		"if [ \"$1\" = \"update\" ]; then exit 0; fi\n" +
		"if [ \"$1\" = \"install\" ]; then exit 0; fi\n" +
		"exit 1\n"
	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "apt-get"),
		[]byte(aptGetContent), 0755))
	t.Setenv("PATH", tmpDir)

	require.NoError(t, installOSPackages(t.Context(), []string{"some-pkg"}))
}

// ---------------------------------------------------------------------------
// detectPackageManager per-manager paths
// ---------------------------------------------------------------------------

func TestDetectPackageManager_APK(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "apk"),
		[]byte("#!/bin/sh\nexit 0\n"), 0755))
	t.Setenv("PATH", tmpDir)

	name, checkFn, installFn := detectPackageManager(t.Context())
	assert.Equal(t, "apk", name)
	assert.NotNil(t, checkFn)
	assert.NotNil(t, installFn)
}

func TestDetectPackageManager_AptGet(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "apt-get"),
		[]byte("#!/bin/sh\nexit 0\n"), 0755))
	t.Setenv("PATH", tmpDir)

	name, checkFn, installFn := detectPackageManager(t.Context())
	assert.Equal(t, "apt-get", name)
	assert.NotNil(t, checkFn)
	assert.NotNil(t, installFn)
}

func TestDetectPackageManager_Brew(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	origGOOS := componentGOOS
	t.Cleanup(func() { componentGOOS = origGOOS })
	componentGOOS = goOSDarwin

	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "brew"),
		[]byte("#!/bin/sh\nexit 0\n"), 0755))
	t.Setenv("PATH", tmpDir)

	name, checkFn, installFn := detectPackageManager(t.Context())
	assert.Equal(t, "brew", name)
	assert.NotNil(t, checkFn)
	assert.NotNil(t, installFn)
}

func TestInstallOSPackages_WithBrewOverride(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip(
			"Linux package manager (apk/apt-get/brew) shim is a #!/bin/sh script; no Windows equivalent",
		)
	}
	origGOOS := componentGOOS
	t.Cleanup(func() { componentGOOS = origGOOS })
	componentGOOS = goOSDarwin

	tmpDir := t.TempDir()
	brewContent := "#!/bin/sh\n" +
		"if [ \"$1\" = \"list\" ] && [ \"$2\" = \"--formula\" ]; then exit 1; fi\n" +
		"if [ \"$1\" = \"install\" ]; then exit 0; fi\n" +
		"exit 1\n"
	require.NoError(t, os.WriteFile(
		filepath.Join(tmpDir, "brew"),
		[]byte(brewContent), 0755))
	t.Setenv("PATH", tmpDir)

	require.NoError(t, installOSPackages(t.Context(), []string{"some-pkg"}))
}

// setup.provides: when every listed program is on PATH, the OS package
// manager is not run at all; otherwise it installs as before.
func TestInstallComponentPackages_ProvidesSkipsInstall(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("package manager shim is a #!/bin/sh script")
	}
	bin := t.TempDir()
	marker := filepath.Join(t.TempDir(), "apk-called")
	require.NoError(t, os.WriteFile(filepath.Join(bin, "apk"), []byte("#!/bin/sh\n"+
		"echo \"$@\" >> "+marker+"\n"+
		"if [ \"$1\" = \"info\" ]; then exit 1; fi\nexit 0\n"), 0o755)) //nolint:gosec // test shim must be executable
	require.NoError(
		t,
		os.WriteFile(filepath.Join(bin, "fake-ocr-tool"), []byte("#!/bin/sh\n"), 0o755),
	) //nolint:gosec // test shim
	t.Setenv("PATH", bin)

	e := &Engine{logger: slog.Default()}
	comp := &domain.Component{Metadata: domain.ComponentMetadata{Name: "provides"}}
	ctx := new(ExecutionContext)
	ctx.Ctx = t.Context()
	ctx.Workflow = new(domain.Workflow)

	e.installComponentPackages(comp, &domain.ComponentSetup{
		OsPackages: []string{"fake-ocr-pkg"}, Provides: []string{"fake-ocr-tool"},
	}, ctx)
	assert.NoFileExists(t, marker, "the provided program is on PATH: no package manager runs")

	e.installComponentPackages(comp, &domain.ComponentSetup{
		OsPackages: []string{"fake-ocr-pkg"}, Provides: []string{"fake-ocr-tool", "not-installed-tool"},
	}, ctx)
	data, err := os.ReadFile(marker)
	require.NoError(t, err, "a missing program still installs the packages")
	assert.Contains(t, string(data), "add --no-cache fake-ocr-pkg")
}

func TestAllOnPath(t *testing.T) {
	assert.True(t, allOnPath([]string{"go"}))
	assert.False(t, allOnPath([]string{"go", "nonexistent_command_xyz_123"}))
	assert.False(t, allOnPath(nil), "nothing listed means nothing is known to be installed")
}

// A setup command gets the folder of its component in COMPONENT_DIR.
func TestRunShellCommand_ComponentDir(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, runShellCommand(t.Context(), dir, `echo ok > "$COMPONENT_DIR/made"`))
	assert.FileExists(t, filepath.Join(dir, "made"))
}

func TestVenvEnv(t *testing.T) {
	assert.Nil(t, venvEnv("", "/usr/bin"), "no Python packages: the command keeps its environment")

	venv := filepath.Join("home", "venvs", "abc")
	bin := "bin"
	if runtime.GOOS == "windows" {
		bin = "Scripts"
	}
	assert.Equal(t, []string{
		"VIRTUAL_ENV=" + venv,
		"PATH=" + filepath.Join(venv, bin) + string(os.PathListSeparator) + "/usr/bin",
	}, venvEnv(venv, "/usr/bin"))
}

func TestRunComponentSetup_CommandsRunInTheVenvOfThePackages(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the command is a sh command")
	}
	origUV := pythonpkg.RunUVFunc
	t.Cleanup(func() { pythonpkg.RunUVFunc = origUV })
	// A stand-in for uv: "uv venv --python VERSION PATH" makes the python of the venv.
	pythonpkg.RunUVFunc = func(_ context.Context, args []string, _ []string) error {
		if args[0] != "venv" {
			return nil
		}
		bin := filepath.Join(args[len(args)-1], "bin")
		if err := os.MkdirAll(bin, 0o750); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(bin, "python"), nil, 0o600)
	}
	t.Setenv("HOME", t.TempDir())

	dir := t.TempDir()
	comp := &domain.Component{
		Metadata: domain.ComponentMetadata{Name: "word-counter"},
		Dir:      dir,
		Setup: &domain.ComponentSetup{
			PythonPackages: []string{"nltk"},
			Commands:       []string{`printf '%s\n%s' "$VIRTUAL_ENV" "$PATH" > "$COMPONENT_DIR/env.txt"`},
		},
	}
	e := &Engine{ctx: t.Context(), logger: slog.New(slog.DiscardHandler)}
	ctx := &ExecutionContext{Ctx: t.Context(), Workflow: &domain.Workflow{}}
	require.NoError(t, e.runComponentSetup(comp, ctx))

	data, err := os.ReadFile(filepath.Join(dir, "env.txt"))
	require.NoError(t, err)
	venv, path, _ := strings.Cut(string(data), "\n")
	assert.NotEmpty(t, venv, "the command knows the venv")
	assert.True(t, strings.HasPrefix(path, filepath.Join(venv, "bin")+string(os.PathListSeparator)),
		"python3 of the command is the one of the venv: PATH=%s", path)
}
