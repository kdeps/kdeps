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

package domain

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// GitHubRef is a parsed GitHub location: owner/repo, optional subpath, optional ref.
type GitHubRef struct {
	Owner   string
	Repo    string
	Subpath string
	Ref     string // branch, tag, or commit; empty means the default branch
}

const (
	gitHubHost        = "github.com"
	minOwnerRepoParts = 2
	treeOrBlobIndex   = 2
	refIndex          = 3
	subpathStart      = 4
)

// gitHubPart is one owner, repo or folder name; gitHubRefName is a branch, tag
// or commit, which may hold slashes. Both also keep the parts safe as paths.
var (
	gitHubPart    = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	gitHubRefName = regexp.MustCompile(`^[A-Za-z0-9_.+-]+(/[A-Za-z0-9_.+-]+)*$`)
)

// ParseGitHubRef accepts:
//
//	user/repo
//	user/repo/path/to/item
//	user/repo@v1.2.0
//	github.com/user/repo/path@main
//	https://github.com/user/repo
//	https://github.com/user/repo@v1.2.0
//	https://github.com/user/repo/tree/v1.2.0/path
func ParseGitHubRef(raw string) (GitHubRef, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return GitHubRef{}, errors.New("empty GitHub ref")
	}
	s, isURL, err := gitHubPath(s)
	if err != nil {
		return GitHubRef{}, err
	}
	ref := ""
	if i := strings.Index(s, "@"); i > 0 {
		ref = s[i+1:]
		s = s[:i]
		if ref == "" {
			return GitHubRef{}, fmt.Errorf("invalid GitHub ref %q: nothing after @", raw)
		}
	}
	parts := strings.Split(strings.Trim(s, "/"), "/")
	if isURL && ref == "" && len(parts) >= subpathStart &&
		(parts[treeOrBlobIndex] == "tree" || parts[treeOrBlobIndex] == "blob") {
		ref = parts[refIndex]
		parts = append(parts[:minOwnerRepoParts:minOwnerRepoParts], parts[subpathStart:]...)
	}
	if len(parts) < minOwnerRepoParts {
		return GitHubRef{}, fmt.Errorf("invalid GitHub ref %q: expected user/repo", raw)
	}
	parts[1] = strings.TrimSuffix(parts[1], ".git")
	for _, p := range parts {
		if !gitHubPart.MatchString(p) || p == "." || p == ".." {
			return GitHubRef{}, fmt.Errorf("invalid GitHub ref %q: expected user/repo", raw)
		}
	}
	if ref != "" && (!gitHubRefName.MatchString(ref) || strings.Contains(ref, "..")) {
		return GitHubRef{}, fmt.Errorf("invalid GitHub ref %q: %q is not a branch, tag or commit", raw, ref)
	}
	return GitHubRef{
		Owner:   parts[0],
		Repo:    parts[1],
		Subpath: strings.Join(parts[minOwnerRepoParts:], "/"),
		Ref:     ref,
	}, nil
}

// gitHubPath cuts the scheme and the host off a ref and reports whether it was
// a URL.
func gitHubPath(s string) (string, bool, error) {
	if !strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "http://") {
		return strings.TrimPrefix(s, gitHubHost+"/"), false, nil
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", true, fmt.Errorf("invalid GitHub URL %q: %w", s, err)
	}
	if u.Host != gitHubHost {
		return "", true, fmt.Errorf("not a %s URL: %s", gitHubHost, s)
	}
	return u.Path, true, nil
}

// String is the short form: owner/repo/path@ref.
func (r GitHubRef) String() string {
	s := r.Owner + "/" + r.Repo
	if r.Subpath != "" {
		s += "/" + r.Subpath
	}
	if r.Ref != "" {
		s += "@" + r.Ref
	}
	return s
}
