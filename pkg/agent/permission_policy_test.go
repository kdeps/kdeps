package agent

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/assets"
	"github.com/kdeps/kdeps/v3/pkg/assetsetup"
)

func TestPermissionPolicy_EmbeddedKeepsTheOldModes(t *testing.T) {
	p := loadPermissionPolicy()
	assert.Equal(t, "allow", p.Default)
	assert.Equal(t, PermissionReadOnly, requiredPermissionIn(p, "read_file"))
	assert.Equal(t, PermissionReadOnly, requiredPermissionIn(p, "web_search"))
	assert.Equal(t, PermissionWorkspaceWrite, requiredPermissionIn(p, "bash_exec"))
	assert.Equal(t, PermissionWorkspaceWrite, requiredPermissionIn(p, "http_request"))
	assert.Equal(t, PermissionWorkspaceWrite, requiredPermissionIn(p, "some_workflow_tool"))
}

func TestPermissionPolicy_DefaultDenyBlocksUnlistedTools(t *testing.T) {
	p, err := parsePermissionPolicy([]byte("default: deny\ntiers:\n  T0: read-only\ntools:\n  read_file: T0\n"))
	require.NoError(t, err)
	assert.Equal(t, PermissionReadOnly, requiredPermissionIn(p, "read_file"))
	assert.Equal(t, PermissionDangerFullAccess, requiredPermissionIn(p, "bash_exec"))
}

func TestPermissionPolicy_UnknownTierFailsClosed(t *testing.T) {
	p, err := parsePermissionPolicy([]byte("default: allow\ntiers:\n  T0: read-only\ntools:\n  mystery: T9\n"))
	require.NoError(t, err)
	assert.Equal(t, PermissionDangerFullAccess, requiredPermissionIn(p, "mystery"))
}

func TestPermissionPolicy_RejectsBadDefaultAndMode(t *testing.T) {
	_, err := parsePermissionPolicy([]byte("default: maybe\n"))
	require.Error(t, err)
	_, err = parsePermissionPolicy([]byte("default: allow\ntiers:\n  T0: bogus\n"))
	require.Error(t, err)
	_, err = parsePermissionPolicy([]byte("default: [\n"))
	require.Error(t, err)
}

func TestPermissionPolicy_CachedUntilReload(t *testing.T) {
	initPermissionPolicy()
	first := loadPermissionPolicy()
	second := loadPermissionPolicy()
	assert.Equal(t, first, second)

	initPermissionPolicy()
	permissionPolicyCache.Lock()
	cleared := permissionPolicyCache.policy == nil
	permissionPolicyCache.Unlock()
	assert.True(t, cleared, "reload drops the cached policy")
	assert.Equal(t, first, loadPermissionPolicy(), "the reread policy matches")
}

func TestPermissionPolicy_UserOverrideSwitchesToDeny(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".kdeps", "policy")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "permission.yaml"),
		[]byte("default: deny\ntiers:\n  T0: read-only\ntools:\n  read_file: T0\n"), 0o600))
	initPermissionPolicy()
	t.Cleanup(initPermissionPolicy)

	p := loadPermissionPolicy()
	assert.Equal(t, "deny", p.Default)
	assert.Equal(t, PermissionDangerFullAccess, requiredPermissionIn(p, "bash_exec"))
	assert.Equal(t, PermissionReadOnly, requiredPermissionIn(p, "read_file"))
}

func TestPermissionPolicy_BrokenUserOverrideFailsClosed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".kdeps", "policy")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "permission.yaml"), []byte("default: maybe\n"), 0o600))
	initPermissionPolicy()
	t.Cleanup(initPermissionPolicy)

	assert.Equal(t, "deny", loadPermissionPolicy().Default)
}

// writeUserPolicy writes a user policy override under home.
func writeUserPolicy(t *testing.T, home, body string) {
	t.Helper()
	dir := filepath.Join(home, ".kdeps", "policy")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "permission.yaml"), []byte(body), 0o600))
}

// A run with no chat does not install the policy set up front, yet every
// stage is checked against it. A missing policy is installed on first use
// instead of failing closed (read-only and workspace-write refused every
// stage, and each run printed "could not be loaded"). The install reloads
// the asset sets, which clears this cache: that must not deadlock.
func TestPermissionPolicy_MissingAssetInstalledOnFirstUse(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "assets", "policy", "permission.yaml"))
	require.NoError(t, err)
	m := regexp.MustCompile(`(?m)^version: (\S+)$`).FindSubmatch(body)
	require.NotNil(t, m)
	version := string(m[1])
	dir := t.TempDir()
	p := filepath.Join(dir, filepath.FromSlash(assets.PublishedPath("policy/permission", version)))
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
	require.NoError(t, os.WriteFile(p, body, 0o600))
	require.NoError(t, assets.WriteIndex(dir, assets.Index{Items: map[string]assets.IndexItem{
		"policy/permission": {
			Latest:   version,
			Versions: []assets.IndexVersion{{Version: version, SHA256: assets.Sum(body)}},
		},
	}}))
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	// Before the Setenv calls, so it runs after they are undone: the install
	// reloads every asset set from the empty test store.
	t.Cleanup(ReloadAssets)

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_ASSETS_URL", srv.URL)
	t.Setenv("KDEPS_ASSETS_DIR", t.TempDir())
	t.Setenv(assets.SourceEnv, "")
	// The real installer: it reloads every asset set after the install.
	assets.SetOnDemand(assetsetup.InstallComponentOnDemand(context.Background(), io.Discard))
	t.Cleanup(func() { assets.SetOnDemand(nil) })
	initPermissionPolicy()

	got := loadPermissionPolicy()
	assert.Empty(t, got.loadErr)
	assert.Equal(t, PermissionReadOnly, requiredPermissionIn(got, "read_file"))
}

func TestPermissionPolicy_MissingAssetNotInstallableFailsClosed(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KDEPS_ASSETS_DIR", t.TempDir())
	t.Setenv(assets.SourceEnv, "")
	assets.SetOnDemand(func(string) error { return assets.ErrNoSuchItem })
	t.Cleanup(func() { assets.SetOnDemand(nil) })
	initPermissionPolicy()
	t.Cleanup(initPermissionPolicy)

	p := loadPermissionPolicy()
	assert.NotEmpty(t, p.loadErr)
	assert.Equal(t, "deny", p.Default)
}
