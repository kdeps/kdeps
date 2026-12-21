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
		{"user/repo", GitHubRef{Owner: "user", Repo: "repo"}},
		{"user/repo@v1.2.0", GitHubRef{Owner: "user", Repo: "repo", Ref: "v1.2.0"}},
		{"user/repo/skills/code-review@main", GitHubRef{Owner: "user", Repo: "repo", Subpath: "skills/code-review", Ref: "main"}},
		{"github.com/user/repo", GitHubRef{Owner: "user", Repo: "repo"}},
		{"https://github.com/user/repo/tree/v1.0.0/path", GitHubRef{Owner: "user", Repo: "repo", Subpath: "path", Ref: "v1.0.0"}},
	}
	for _, c := range cases {
		got, err := ParseGitHubRef(c.in)
		require.NoError(t, err, c.in)
		assert.Equal(t, c.want, got, c.in)
	}
	_, err := ParseGitHubRef("not-a-ref")
	require.Error(t, err)
}
