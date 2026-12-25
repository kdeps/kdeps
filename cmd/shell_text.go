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

package cmd

import (
	"os"
	"runtime"
	"strings"
	"text/template"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/assets"
)

// shellAsset is defaults/shell.yaml: the text of the commands kdeps prints
// for the user to paste, for each shell, and the rules that pick the shell.
type shellAsset struct {
	Pick []struct {
		Env   string `yaml:"env"`
		OS    string `yaml:"os"`
		Shell string `yaml:"shell"`
	} `yaml:"pick"`
	Shells map[string]shellForms `yaml:"shells"`
}

// shellForms are the text/template forms of one shell.
type shellForms struct {
	Var     string `yaml:"var"`
	Set     string `yaml:"set"`
	Output  string `yaml:"output"`
	Request string `yaml:"request"`
}

// shellRequestData fills the request form.
type shellRequestData struct {
	Method, URL, Token, Body string
}

// readShellAsset returns defaults/shell.yaml (test-replaceable).
//
//nolint:gochecknoglobals // test-replaceable
var readShellAsset = func() ([]byte, error) {
	return assets.Open("defaults").ReadFile("defaults/shell.yaml")
}

// shellGOOS is the operating system the pick rules see (test-replaceable).
//
//nolint:gochecknoglobals // test-replaceable
var shellGOOS = runtime.GOOS

// userShell returns the forms of the shell the pick rules choose. They are
// empty when the asset cannot be read or names no such shell.
func userShell() shellForms {
	data, err := readShellAsset()
	if err != nil {
		return shellForms{}
	}
	var a shellAsset
	if yaml.Unmarshal(data, &a) != nil {
		return shellForms{}
	}
	for _, r := range a.Pick {
		if (r.Env == "" || os.Getenv(r.Env) != "") && (r.OS == "" || r.OS == shellGOOS) {
			return a.Shells[r.Shell]
		}
	}
	return shellForms{}
}

// renderShell executes form with data. An empty or bad form gives "".
func renderShell(form string, data any) string {
	if form == "" {
		return ""
	}
	t, err := template.New("shell").Parse(form)
	if err != nil {
		return ""
	}
	var b strings.Builder
	if t.Execute(&b, data) != nil {
		return ""
	}
	return b.String()
}

// shellPath is path as the user types it in a shell: in quotes when it has a
// space or a sign that a shell reads.
func shellPath(path string) string {
	special := func(r rune) bool {
		return !unicode.In(r, unicode.Letter, unicode.Digit, unicode.Mark) && !strings.ContainsRune(`._-+/\:@%,=~`, r)
	}
	switch {
	case !strings.ContainsFunc(path, special):
		return path
	case shellGOOS != goosWindows && strings.ContainsAny(path, "\"$`!"):
		return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
	default:
		return `"` + path + `"`
	}
}

// shellVar is a reference to the variable name in the user's shell.
func shellVar(name string) string {
	forms := userShell()
	if out := renderShell(forms.Var, map[string]string{"Name": name}); out != "" {
		return out
	}
	return name
}

// shellSet is a line that sets the variable name to value in the user's shell.
func shellSet(name, value string) string {
	forms := userShell()
	if out := renderShell(forms.Set, map[string]string{"Name": name, "Value": value}); out != "" {
		return out
	}
	return name + "=" + value
}

// shellOutput is the output of command in the user's shell, for use inside
// a double-quoted string, or "" when the asset has no such form.
func shellOutput(command string) string {
	return renderShell(userShell().Output, map[string]string{"Command": command})
}

// shellRequest is a curl command for the user's shell, or "" when the asset
// has none.
func shellRequest(d shellRequestData) string {
	forms := userShell()
	return renderShell(forms.Request, d)
}
