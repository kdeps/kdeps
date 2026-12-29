package worktree

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestTmpLook(t *testing.T) {
	dir, _ := filepath.EvalSymlinks(t.TempDir())
	sh := func(d string, env []string, args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = d
		cmd.Env = append(os.Environ(), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("git %v: %v", args, err)
		}
		return string(out)
	}
	sh(dir, nil, "init", "--quiet")
	sh(dir, nil, "config", "core.autocrlf", "true")
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("one\ntwo\n"), 0o600)
	sh(dir, nil, "add", "-A")
	sh(dir, nil, "commit", "--quiet", "-m", "first")
	st := func(name, path string) {
		info, err := os.Stat(path)
		if err != nil {
			t.Logf("%s: %v", name, err)
			return
		}
		t.Logf("%s: %s size=%d mtime=%s", name, path, info.Size(), info.ModTime().Format(time.RFC3339Nano))
	}
	for _, how := range []string{"go", "sh"} {
		c, err := New(t.Context(), dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("=== %s: base=%s head=%s top=%s", how, c.base, c.head, c.top)
		path := filepath.Join(c.Dir(), "b.txt")
		st("file before", path)
		if how == "go" {
			os.WriteFile(path, []byte("right\ntwo\n"), 0o600)
		} else {
			out, err := exec.Command("bash", "-c", `printf 'right\ntwo\n' > "$1"`, "x", filepath.ToSlash(path)).CombinedOutput()
			t.Logf("bash: %s %v", out, err)
		}
		st("file after", path)
		index, _ := git(t.Context(), c.top, nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
		st("index", index)
		t.Logf("entry:\n%s", sh(c.top, nil, "ls-files", "--debug", "b.txt"))
		time.Sleep(1300 * time.Millisecond)
		done, err := snapshot(t.Context(), c.top, c.base)
		t.Logf("snapshot FIRST: %s base %s %v", done, c.base, err)
		t.Logf("what changed: %q", sh(c.top, nil, "diff", "--stat", c.base, done))
		plain := func(name string, pkgGit bool) {
			own := filepath.Join(t.TempDir(), "index")
			data, err := os.ReadFile(index)
			t.Logf("%s read index: %d bytes, %v", name, len(data), err)
			os.WriteFile(own, data, 0o600)
			st("own", own)
			env := []string{"GIT_INDEX_FILE=" + own}
			if pkgGit {
				_, err = git(t.Context(), c.top, env, "add", "--all")
				tree, _ := git(t.Context(), c.top, env, "write-tree")
				t.Logf("%s (flags of the package): add %v tree %s", name, err, tree)
				return
			}
			t.Logf("%s add: %q tree %s", name, sh(c.top, env, "add", "--all"), sh(c.top, env, "write-tree"))
		}
		t.Logf("head tree: %s", sh(c.top, nil, "rev-parse", "HEAD^{tree}"))
		plain("A", false)
		plain("B", true)
		plain("C", false)
		done, err = snapshot(t.Context(), c.top, c.base)
		t.Logf("snapshot LAST: %s base %s %v", done, c.base, err)
		c.remove(t.Context())
	}
}
