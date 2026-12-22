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
	for _, c := range cases {
		got, err := ParseGitHubRef(c.in)
		require.NoError(t, err, c.in)
		assert.Equal(t, c.want, got, c.in)
	}
	_, err := ParseGitHubRef("not-a-ref")
	require.Error(t, err)
}
