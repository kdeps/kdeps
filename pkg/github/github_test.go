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

package github_test

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/github"
	"github.com/kdeps/kdeps/v3/tests/githubtest"
)

func client(g *githubtest.GitHub) *github.Client {
	return &github.Client{HTTP: &http.Client{Transport: g}, Token: "t", Pause: time.Millisecond}
}

func target(number int) github.Target { return github.Target{Repo: githubtest.Repo, Number: number} }

func titles(items []github.Item) []string {
	out := []string{}
	for _, item := range items {
		out = append(out, item.Kind+" "+item.Title)
	}
	return out
}

func TestTargetOf(t *testing.T) {
	for text, want := range map[string]github.Target{
		"ann/shop":                                    target(0),
		"\tann/shop#7\n":                              target(7),
		"https://github.com/ann/shop":                 target(0),
		"https://github.com/ann/shop.git":             target(0),
		"git@github.com:ann/shop.git":                 target(0),
		"https://github.com/ann/shop/issues/7":        target(7),
		"https://github.com/ann/shop/pull/7/files":    target(7),
		"https://github.com/ann/shop/tree/main":       target(0),
		`{"repo":"ann/shop","number":7,"title":"x"}`:  target(7),
		`{"repo":"ann/shop#7"}`:                       target(7),
		"https://github.com/ann/shop/issues/7#note-1": target(7),
	} {
		got, err := github.TargetOf(text)
		require.NoError(t, err, text)
		assert.Equal(t, want, got, text)
	}
	got, err := github.TargetOf(map[string]any{"repo": "ann/shop", "number": 7.0})
	require.NoError(t, err)
	assert.Equal(t, "ann/shop#7", got.String())
	assert.Equal(t, "ann/shop", target(0).String())
	for _, bad := range []any{
		"", "shop", "ann/..", "ann/shop/../x", "https://github.com/ann", "http://[", "a b/c", "{}", 7,
	} {
		_, err = github.TargetOf(bad)
		require.Error(t, err, bad)
	}
}

func TestList(t *testing.T) {
	g := githubtest.New()
	g.Add("Old", "", "bob", time.Hour).Labels = []githubtest.Label{{Name: "bug"}}
	g.Add("A fix", "", "eve", time.Minute, githubtest.File{Filename: "a.go"})
	g.Add("New", "See <!-- a hint of the template --> this\r\n", "bob", 30*time.Second)
	g.Say(1, "bob", "@Shop-bot why?", 20*time.Second)
	g.Say(1, "stale[bot]", "Too old", 10*time.Second)
	g.Issues[0].State = "closed"

	items, err := client(g).List(t.Context(), githubtest.Repo, github.ListOptions{})
	require.NoError(t, err)
	assert.Equal(t, []string{"issue New", "pull A fix", "issue Old"}, titles(items), "the newest first")
	assert.Equal(t, "See  this", items[0].Text)
	assert.Equal(t, "fix", items[1].Branch)
	assert.Equal(t, "abc123", items[1].Commit)

	after, err := client(g).List(t.Context(), githubtest.Repo, github.ListOptions{
		Take: []string{"Issues", "pulls", "comments"}, After: items[2].Cursor, Limit: 3,
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"pull A fix", "issue New", "comment Old"}, titles(after), "the oldest first")
	assert.Equal(t, []string{"bug"}, after[2].Labels, "a comment has the labels of its issue")
	assert.False(t, after[2].Automatic)

	for name, test := range map[string]struct {
		options github.ListOptions
		want    []string
	}{
		"mention": {github.ListOptions{Take: []string{"comments"}, Mention: "@shop-bot"}, []string{"comment Old"}},
		"label":   {github.ListOptions{Label: "BUG", Take: []string{"pulls", "comments"}}, []string{"comment Old", "comment Old"}},
		"open":    {github.ListOptions{State: "open", Take: []string{"issues", "comments"}}, []string{"issue New"}},
		"closed":  {github.ListOptions{State: "closed"}, []string{"issue Old"}},
		"limit":   {github.ListOptions{Limit: 1}, []string{"issue New"}},
		"day":     {github.ListOptions{After: "2999-01-01"}, []string{}},
	} {
		items, err = client(g).List(t.Context(), githubtest.Repo, test.options)
		require.NoError(t, err, name)
		assert.Equal(t, test.want, titles(items), name)
	}
	for want, options := range map[string]github.ListOptions{
		`take: "stars"`:      {Take: []string{"stars"}},
		`state: "merged"`:    {State: "merged"},
		`"today" is no time`: {After: "today"},
	} {
		_, err = client(g).List(t.Context(), githubtest.Repo, options)
		require.ErrorContains(t, err, want)
	}
}

// The lists come one after the other. What is newer than the first answer waits
// for the next look, so that the cursor does not go past it.
func TestList_LeavesTheLastSeconds(t *testing.T) {
	g := githubtest.New()
	g.Add("One", "", "bob", 10*time.Second)
	g.Add("Two", "", "bob", 10*time.Second)
	g.Add("Just now", "", "bob", 0)
	options := github.ListOptions{After: g.Now.Add(-time.Minute).Format(time.RFC3339), Limit: 1}
	var seen []string
	for range 4 {
		items, err := client(g).List(t.Context(), githubtest.Repo, options)
		require.NoError(t, err)
		seen = append(seen, titles(items)...)
		if len(items) > 0 {
			options.After = items[0].Cursor
		}
	}
	assert.Equal(t, []string{"issue One", "issue Two"}, seen, "two of the same second both come")
	g.Now = g.Now.Add(5 * time.Second)
	items, err := client(g).List(t.Context(), githubtest.Repo, options)
	require.NoError(t, err)
	assert.Equal(t, []string{"issue Just now"}, titles(items))
}

func TestList_ManyAndDeleted(t *testing.T) {
	g := githubtest.New()
	for i := range 250 {
		g.Add(strconv.Itoa(i), "", "bob", time.Hour-time.Duration(i)*time.Second)
	}
	g.Say(900, "bob", "on a deleted issue", time.Minute)
	g.Say(1, "bob", "a", time.Minute)
	g.Say(1, "bob", "b", time.Minute)
	items, err := client(g).List(t.Context(), githubtest.Repo, github.ListOptions{
		Take: []string{"issues", "comments"}, After: "2020-01-01", Limit: 1000,
	})
	require.NoError(t, err)
	require.Len(t, items, 252)
	assert.Equal(t, "0", items[0].Title)

	for _, path := range []string{"/issues", "/issues/1"} {
		g.Fail = func(req *http.Request) *http.Response {
			if strings.HasSuffix(req.URL.Path, path) {
				return githubtest.Answer(http.StatusTeapot, `{}`)
			}
			return nil
		}
		_, err = client(
			g,
		).List(t.Context(), githubtest.Repo, github.ListOptions{Take: []string{"issues", "comments"}, Limit: 300})
		require.ErrorContains(t, err, "GitHub answered 418")
	}
}

const patch = "@@ -1,3 +1,4 @@ func main\n package main\n-old\n+new\n+more\n end\n\\ No newline at end of file"

func TestRead_Pull(t *testing.T) {
	g := githubtest.New()
	g.Add("A fix", "Please look", "bob", time.Hour,
		githubtest.File{Filename: "main.go", Status: "modified", Additions: 2, Deletions: 1, Patch: patch},
		githubtest.File{Filename: "web/package-lock.json", Status: "modified", Patch: patch},
		githubtest.File{Filename: "logo.png", Status: "added"},
	).PullRequest["merged_at"] = "2027-01-01T00:00:00Z"
	g.Say(1, "codecov[bot]", "98%", 50*time.Minute)
	g.Say(1, "ann", "My answer\n\n<!-- kdeps -->", 40*time.Minute)
	g.Note(1, "eve", "Why?", "main.go", 2)

	got, err := client(g).Read(t.Context(), target(1), 0)
	require.NoError(t, err)
	assert.Equal(t, "pull", got.Kind)
	assert.Equal(t, "merged", got.State)
	assert.Equal(t, "main", got.Into)
	assert.Len(t, got.Files, 3)
	assert.Equal(t, []string{"web/package-lock.json", "logo.png"}, got.LeftOut)
	assert.Contains(
		t,
		got.Diff,
		"=== main.go (modified)\n@@ -1,3 +1,4 @@ func main\n1  package main\n-old\n2 +new\n3 +more\n4  end\n",
	)
	assert.Len(t, got.Comments, 4, "a review without a text is no comment")
	assert.Equal(t, "My answer", got.Comments[2].Text)
	assert.NotContains(t, got.Conversation, "98%", "the report of another program")
	assert.Contains(t, got.Conversation, "My answer")
	assert.Contains(t, got.Conversation, "about main.go line 2:\nWhy?")

	g.Notes = nil
	got, err = client(g).Read(t.Context(), target(1), 10)
	require.NoError(t, err)
	assert.Empty(t, got.Diff)
	assert.Len(t, got.LeftOut, 3)

	for _, path := range []string{"/issues/1", "/pulls/1", "/issues/1/comments", "/pulls/1/reviews", "/files"} {
		g.Fail = func(req *http.Request) *http.Response {
			if strings.HasSuffix(req.URL.Path, path) {
				return githubtest.Answer(http.StatusTeapot, `<html>`)
			}
			return nil
		}
		_, err = client(g).Read(t.Context(), target(1), 0)
		require.ErrorContains(t, err, "418", path)
	}
	_, err = client(g).Read(t.Context(), target(0), 0)
	require.ErrorIs(t, err, github.ErrNoNumber)
}

func TestSend(t *testing.T) {
	g := githubtest.New()
	issue := g.Add("Crash", "It stops", "bob", time.Hour)
	issue.Labels = []githubtest.Label{{Name: "question"}, {Name: "gone"}}
	done, err := client(g).Send(t.Context(), target(1), github.Answer{
		Text: " Thanks! ", Labels: []string{"BUG", "question"}, RemoveLabels: []string{"Question", "never"},
		Assign: []string{"@eve", ""}, Close: true, Reason: "not_planned",
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"gone", "bug"}, done.Labels)
	assert.Equal(t, "new", done.Comment)
	assert.Equal(t, "closed", done.State)
	assert.Equal(t, "closed not_planned", issue.State+" "+issue.StateReason)
	assert.Equal(t, []string{"eve"}, issue.Assignees)
	assert.Equal(t, []string{"Thanks!\n\n<!-- kdeps -->"}, g.On(1))
	assert.Contains(t, done.URL, "#issuecomment-")

	// The same name changes the comment, but never the one of somebody else.
	g.Say(1, "bob", "Mine <!-- kdeps:review -->", 0)
	for _, text := range []string{"First", "Second"} {
		done, err = client(g).Send(t.Context(), target(1), github.Answer{Text: text, Name: "review", Close: true})
		require.NoError(t, err)
	}
	assert.Equal(t, "changed", done.Comment)
	assert.Equal(t, []string{
		"Thanks!\n\n<!-- kdeps -->", "Mine <!-- kdeps:review -->", "Second\n\n<!-- kdeps:review -->",
	}, g.On(1))

	// The token of GitHub Actions is a bot, and cannot ask for its name.
	g.App = true
	g.Say(1, "github-actions[bot]", "Old <!-- kdeps:triage -->", 0)
	done, err = client(g).Send(t.Context(), target(1), github.Answer{
		Text: strings.Repeat("é", 70000), Name: "triage", Labels: []string{"brand new"}, NewLabels: true,
	})
	require.NoError(t, err)
	assert.Equal(t, "changed", done.Comment)
	last := g.On(1)[3]
	assert.Contains(t, last, "it is too long for GitHub")
	assert.LessOrEqual(t, len([]rune(last)), 65536)
}

func TestSend_Notes(t *testing.T) {
	g := githubtest.New()
	g.Add("A fix", "", "bob", time.Hour, githubtest.File{Filename: "main.go", Patch: patch})
	answer := github.Answer{Text: "Two things.", Name: "review", Notes: []github.Note{
		{File: "main.go", Line: 2, Text: "Use a constant"},
		{File: "main.go", Line: 2, Text: "Again"},
		{
			File: "main.go",
			Line: 90,
			Text: "Not in the diff",
		},
		{File: "README.md", Text: "No docs"},
		{File: "main.go", Line: 3},
	}}
	done, err := client(g).Send(t.Context(), target(1), answer)
	require.NoError(t, err)
	assert.Equal(t, 1, done.Notes)
	require.Len(t, g.Notes, 1)
	assert.Equal(t, "Use a constant\n\n<!-- kdeps:review -->", g.Notes[0].Body)
	assert.Equal(t, []string{
		"Two things.\n\n`main.go:90`: Not in the diff\n\n`README.md`: No docs\n\n<!-- kdeps:review -->",
	}, g.On(1))

	done, err = client(g).Send(t.Context(), target(1), answer)
	require.NoError(t, err)
	assert.Equal(t, 0, done.Notes, "a line gets one note")
	assert.Len(t, g.On(1), 1)
}

func TestSend_Refused(t *testing.T) {
	g := githubtest.New()
	g.Add("Crash", "", "bob", time.Hour).Labels = []githubtest.Label{{Name: "bug"}}
	g.Add("A fix", "", "bob", time.Hour, githubtest.File{Filename: "main.go", Patch: patch})
	g.Say(1, "bob", "Hm", 0)
	for want, answer := range map[string]github.Answer{
		"nothing to do":      {Text: "  "},
		"a name cannot have": {Text: "x", Name: "a-->b"},
		`reason: "done"`:     {Close: true, Reason: "done"},
		`no label "crash"; it has: bug, question. Set new_labels`: {Labels: []string{"crash"}},
		"only a pull request has lines":                           {Notes: []github.Note{{File: "a", Line: 1, Text: "b"}}},
	} {
		_, err := client(g).Send(t.Context(), target(1), answer)
		require.ErrorContains(t, err, want)
	}
	_, err := client(g).Send(t.Context(), target(0), github.Answer{Text: "x"})
	require.ErrorIs(t, err, github.ErrNoNumber)
	assert.Len(t, g.On(1), 1, "nothing is written")

	note := []github.Note{{File: "main.go", Line: 2, Text: "b"}}
	for call, test := range map[string]struct {
		number int
		answer github.Answer
	}{
		"GET /issues/1":               {1, github.Answer{Text: "x"}},
		"GET /labels":                 {1, github.Answer{Labels: []string{"question"}}},
		"POST /issues/1/labels":       {1, github.Answer{Labels: []string{"question"}}},
		"DELETE /issues/1/labels/bug": {1, github.Answer{RemoveLabels: []string{"bug"}}},
		"POST /issues/1/assignees":    {1, github.Answer{Assign: []string{"eve"}}},
		"PATCH /issues/1":             {1, github.Answer{Close: true}},
		"POST /issues/1/comments":     {1, github.Answer{Text: "x"}},
		"GET /issues/1/comments":      {1, github.Answer{Text: "x", Name: "n"}},
		"GET /user":                   {1, github.Answer{Text: "x", Name: "n"}},
		"GET /pulls/2/files":          {2, github.Answer{Notes: note}},
		"GET /pulls/2/comments":       {2, github.Answer{Notes: note}},
		"POST /pulls/2/reviews":       {2, github.Answer{Notes: note}},
	} {
		g.Fail = func(req *http.Request) *http.Response {
			if req.Method+" "+strings.TrimPrefix(req.URL.Path, "/repos/"+githubtest.Repo) == call {
				return githubtest.Answer(http.StatusTeapot, `{"message":"Broken."}`)
			}
			return nil
		}
		_, err = client(g).Send(t.Context(), target(test.number), test.answer)
		require.ErrorContains(t, err, "GitHub answered 418: Broken", call)
	}
}

func TestErrors(t *testing.T) {
	g := githubtest.New()
	c := client(g)
	for _, test := range []struct {
		token, want string
		resp        func() *http.Response
	}{
		{"t", "make a new one on", func() *http.Response { return githubtest.Answer(401, `{"message":"Bad credentials"}`) }},
		{"t", "It needs the permission issues: write", func() *http.Response {
			return githubtest.Answer(403, `{"message":"no"}`, "X-Accepted-GitHub-Permissions", "issues=write")
		}},
		{"", "takes only 60 in an hour", func() *http.Response {
			return githubtest.Answer(403, `{}`, "X-RateLimit-Remaining", "0", "X-RateLimit-Reset", "1798907563")
		}},
		{"t", "(try again in 30 seconds)", func() *http.Response { return githubtest.Answer(429, `{}`, "Retry-After", "30") }},
		{"t", "takes no more calls for now", func() *http.Response { return githubtest.Answer(429, `{}`) }},
		{"", "does not show this without a token", func() *http.Response { return githubtest.Answer(404, `{}`) }},
		{"t", "the token has access", func() *http.Response { return githubtest.Answer(404, `{}`) }},
		{"t", `Validation Failed: [{"code":"x"}]`, func() *http.Response {
			return githubtest.Answer(422, `{"message":"Validation Failed","errors":[{"code":"x"}]}`)
		}},
		{"t", "is not JSON", func() *http.Response { return githubtest.Answer(200, `<html>`) }},
		{"t", "GitHub answered 502", func() *http.Response { return githubtest.Answer(502, ``) }},
	} {
		c.Token = test.token
		g.Fail = func(*http.Request) *http.Response { return test.resp() }
		_, err := c.Read(t.Context(), target(1), 0)
		require.ErrorContains(t, err, test.want)
	}
	assert.Equal(t, 3, strings.Count(strings.Join(g.Calls[len(g.Calls)-3:], ""), "GET "), "a read is tried again")

	c.Pause = time.Hour
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	_, err := c.Read(ctx, target(1), 0)
	require.ErrorIs(t, err, ctx.Err())
	_, err = c.Read(ctx, target(1), 0)
	require.Error(t, err)
	c.Root = "http://[" // no address
	_, err = c.Read(t.Context(), target(1), 0)
	require.Error(t, err)
}

func TestFromEvent(t *testing.T) {
	user := map[string]any{"login": "bob", "type": "User"}
	issue := map[string]any{"number": 7, "title": "Crash", "body": "It stops", "user": user, "state": "open",
		"author_association": "OWNER", "created_at": "2027-01-02T10:00:00Z", "id": 5}
	repo := map[string]any{"full_name": "ann/shop"}
	item, ok := github.FromEvent(map[string]any{"action": "opened", "issue": issue, "repository": repo})
	require.True(t, ok)
	assert.Equal(t, "issue Crash", item.Kind+" "+item.Title)
	assert.True(t, item.Member)
	assert.Equal(t, "2027-01-02T10:00:00Z/0/5", item.Cursor)

	item, ok = github.FromEvent(map[string]any{"issue": issue, "repository": repo,
		"comment": map[string]any{"id": 9, "body": "Hi", "user": map[string]any{"login": "x[bot]"}}})
	require.True(t, ok)
	assert.Equal(t, "comment Hi It stops", item.Kind+" "+item.Text+" "+item.IssueText)
	assert.True(t, item.Automatic)
	assert.False(t, item.Member)

	issue["head"] = map[string]any{"ref": "fix", "sha": "abc"}
	item, ok = github.FromEvent(map[string]any{"pull_request": issue, "repository": repo})
	require.True(t, ok)
	assert.Equal(t, "pull fix", item.Kind+" "+item.Branch)

	for _, other := range []map[string]any{{"text": "hi"}, {"issue": issue}, {"repository": repo}, {"x": func() {}}} {
		_, ok = github.FromEvent(other)
		assert.False(t, ok)
	}
}

func TestWants(t *testing.T) {
	comment := github.Item{Kind: github.KindComment, Title: "Ask @bot", Text: "Hi", State: "open"}
	usual := github.ListOptions{}
	assert.False(t, usual.Wants(comment))
	assert.True(t, usual.Wants(github.Item{Kind: github.KindPull}))
	all := github.ListOptions{Take: []string{"comments"}, Mention: "@BOT"}
	assert.False(t, all.Wants(comment), "the title is not what the person wrote now")
	comment.Text = "Hi @bot"
	assert.True(t, all.Wants(comment))
}
