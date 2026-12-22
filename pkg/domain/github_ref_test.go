package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseGitHubRef(t *testing.T) {
	cases := []struct {
		in   string
		want GitHubRef
	}{
		{
			in: "user/repo",
			want: GitHubRef{
				Owner: "user",
				Repo:  "repo",
			},
		},
		{
			in: "user/repo@v1.2.0",
			want: GitHubRef{
				Owner: "user",
				Repo:  "repo",
				Ref:   "v1.2.0",
			},
		},
		{
			in: "user/repo/skills/code-review@main",
			want: GitHubRef{
				Owner:   "user",
				Repo:    "repo",
				Subpath: "skills/code-review",
				Ref:     "main",
			},
		},
		{
			in: "github.com/user/repo",
			want: GitHubRef{
				Owner: "user",
				Repo:  "repo",
			},
		},
		{
			in: "https://github.com/user/repo/tree/v1.0.0/path",
			want: GitHubRef{
				Owner:   "user",
				Repo:    "repo",
				Subpath: "path",
				Ref:     "v1.0.0",
			},
		},
	}
	cases = append(cases, []struct {
		in   string
		want GitHubRef
	}{
		{in: "https://github.com/user/repo@v2", want: GitHubRef{Owner: "user", Repo: "repo", Ref: "v2"}},
		{in: "https://github.com/user/repo.git", want: GitHubRef{Owner: "user", Repo: "repo"}},
		{in: "user/repo@feature/x", want: GitHubRef{Owner: "user", Repo: "repo", Ref: "feature/x"}},
		{
			in:   "https://github.com/user/repo/blob/main/docs/a.md",
			want: GitHubRef{Owner: "user", Repo: "repo", Subpath: "docs/a.md", Ref: "main"},
		},
		{
			in:   "https://github.com/user/repo/docs",
			want: GitHubRef{Owner: "user", Repo: "repo", Subpath: "docs"},
		},
	}...)
	for _, c := range cases {
		got, err := ParseGitHubRef(c.in)
		require.NoError(t, err, c.in)
		assert.Equal(t, c.want, got, c.in)
	}
	for _, bad := range []string{
		"", "not-a-ref", "user/repo@", "user/../x", "user/repo/../../x", "user/repo@../x", "a b/c",
		"https://gitlab.com/user/repo", "https://github.com/user", "https://github.com/%zz", "user//x",
	} {
		_, err := ParseGitHubRef(bad)
		require.Error(t, err, bad)
	}
	assert.Equal(t, "u/r/a/b@v1", GitHubRef{Owner: "u", Repo: "r", Subpath: "a/b", Ref: "v1"}.String())
}
