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

package listen

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestFile_KeepsTheLineOfAFailedRun(t *testing.T) {
	for framing, lines := range map[string][2]string{
		"":                       {"good", "bad line"},
		domain.ListenFramingJSON: {`{"id":1}`, `{"fail":true,"id":2}`},
	} {
		dir, rec, out, opts := setup(t)
		exec := opts.Exec
		opts.Exec = func(ctx context.Context, id string, ev Event) (any, error) {
			res, err := exec(ctx, id, ev)
			if ev["line"] == "bad line" {
				err = errors.New("run failed")
			}
			return res, err
		}
		path := filepath.Join(dir, "in.log")
		require.NoError(t, os.WriteFile(path, []byte(lines[1]+"\n"+lines[0]+"\n"), 0o600))
		specs := []domain.ListenSpec{{ID: "in", File: &domain.ListenFileSpec{Path: path, Framing: framing}}}
		require.NoError(t, runFor(t, specs, opts, func() bool { return rec.count() == 2 }))

		kept := statePath(dir, "in", "failed")
		data, err := os.ReadFile(kept)
		require.NoError(t, err)
		assert.Equal(t, lines[1]+"\n", string(data), "only the failed line, ready to go back")
		assert.Contains(t, out.String(), "[listen in] the line of the failed run is kept in "+kept)
	}
}

func TestKeepFailedLines_NoFolder(t *testing.T) {
	dir, _, out, opts := setup(t)
	opts.Logger = slog.New(slog.DiscardHandler)
	blocker := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))
	failed := errors.New("run failed")
	exec := keepFailedLines(func(context.Context, string, Event) (any, error) { return nil, failed },
		"", filepath.Join(blocker, "x", "in.failed"), opts)
	_, err := exec(t.Context(), "in", Event{"line": "a"})
	require.ErrorIs(t, err, failed)
	assert.NotContains(t, out.String(), "is kept")
}
