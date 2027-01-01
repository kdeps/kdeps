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

package config

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppleToolsMissing(t *testing.T) {
	origOS, origArch, origDir, origLook := runtimeGOOS, runtimeGOARCH, appleToolsDir, execLookPath
	t.Cleanup(func() {
		runtimeGOOS, runtimeGOARCH, appleToolsDir, execLookPath = origOS, origArch, origDir, origLook
	})
	there := t.TempDir()
	for _, tc := range []struct {
		goos, arch, dir, cc string
		want                bool
	}{
		{"darwin", "arm64", "", "/usr/bin/cc", true},
		{"darwin", "arm64", there + "/gone", "", true},
		{"darwin", "arm64", there, "/usr/bin/cc", false},
		{"darwin", "arm64", "", "/opt/nix/bin/cc", false},
		{"darwin", "amd64", "", "", false},
		{"linux", "arm64", "", "", false},
	} {
		runtimeGOOS, runtimeGOARCH = tc.goos, tc.arch
		appleToolsDir = func(context.Context) string { return tc.dir }
		execLookPath = func(string) (string, error) {
			if tc.cc == "" {
				return "", errors.New("not found")
			}
			return tc.cc, nil
		}
		assert.Equal(t, tc.want, AppleToolsMissing(t.Context()), "%+v", tc)

		r := &doctorRunner{healthy: true}
		r.appleTools(t.Context())
		if !tc.want {
			assert.Empty(t, r.checks)
			continue
		}
		require.Len(t, r.checks, 1)
		assert.Equal(t, HealthPass, r.checks[0].Status, "a model runs without the tools")
		assert.Contains(t, r.checks[0].Message, "xcode-select --install")
	}
}
