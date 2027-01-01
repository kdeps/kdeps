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

package homepath_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kdeps/kdeps/v3/pkg/homepath"
)

func TestExpand(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for path, want := range map[string]string{
		"~":          home,
		"~/":         home,
		"~/a/b.txt":  filepath.Join(home, "a", "b.txt"),
		"~ann/x":     "~ann/x",
		"./~/x":      "./~/x",
		"a/~/x":      "a/~/x",
		"":           "",
		"/srv/x.txt": "/srv/x.txt",
	} {
		assert.Equal(t, want, homepath.Expand(path), path)
	}
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	assert.Equal(t, "~/x", homepath.Expand("~/x"), "no home folder")
}
