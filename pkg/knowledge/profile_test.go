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

package knowledge

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/config"
)

func TestConfiguredUsesTheRunningAgentsProfile(t *testing.T) {
	all, shop := t.TempDir(), t.TempDir()
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("knowledge:\n  vault: '"+all+"'\n  recall: {hops: 1}\n"+
		"agents:\n  shop:\n    knowledge: {vault: '"+shop+"'}\n"), 0o600))
	t.Setenv("KDEPS_CONFIG_PATH", file)
	t.Cleanup(func() { _, _ = config.LoadWithAgent("") })

	_, err := config.LoadWithAgent("shop")
	require.NoError(t, err)
	vault, kc := Configured()
	assert.Equal(t, shop, vault)
	assert.Equal(t, 1, kc.Recall.Hops, "the profile keeps the other settings")

	_, err = config.LoadWithAgent("blog")
	require.NoError(t, err)
	vault, _ = Configured()
	assert.Equal(t, all, vault)
}

func TestPromptsFromBeforeRecallPlain(t *testing.T) {
	p, err := parsePrompts([]byte("recall: x\nrecall_none: y\n"))
	require.NoError(t, err)
	assert.NotNil(t, p[PromptRecallPlain])
	_, err = parsePrompts([]byte("recall: x\nrecall_none: y\nrecall_plain: '{{.A'\n"))
	require.Error(t, err)
}
