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

package recording_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/recording"
)

// fakeFFmpeg writes a stand-in that logs its arguments, says that the
// recording is 50 minutes long with silences, and writes the file it is asked for.
func fakeFFmpeg(t *testing.T, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell stand-in")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	if script == "" {
		script = `echo "$*" >> ` + log + `
case "$*" in *silencedetect*)
echo "  Duration: 00:50:00.00, start: 0" >&2
echo "[silencedetect] silence_end: 1100.5 | silence_duration: 1" >&2
echo "[silencedetect] silence_end: 300 | silence_duration: 1" >&2;; esac
for last; do :; done
case "$last" in file:*) echo sound > "${last#file:}";; esac`
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ffmpeg"), []byte("#!/bin/sh\n"+script+"\n"), 0o700))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func file(t *testing.T, name string, size int, head string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	data := make([]byte, size)
	copy(data, head)
	require.NoError(t, os.WriteFile(path, data, 0o600))
	return path
}

func TestPrepare_AsItIs(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // no ffmpeg needed
	path := file(t, "a.MP3", 2<<20, "")
	parts, done, err := recording.Prepare(t.Context(), path, recording.Limits{
		Reads: []string{"mp3"}, Format: "mp3", MaxBytes: 24 << 20, MaxSeconds: 1200,
	})
	require.NoError(t, err)
	done()
	assert.Equal(t, []recording.Part{{Path: path}}, parts)
	opus := file(t, "a.ogg", 300, "OggS....OpusHead")
	_, _, err = recording.Prepare(t.Context(), opus, recording.Limits{Reads: []string{"ogg"}})
	require.NoError(t, err)
	_, _, err = recording.Prepare(
		t.Context(),
		opus,
		recording.Limits{Reads: []string{"ogg", "wav"}, NoOpus: true, Format: "wav"},
	)
	require.ErrorContains(t, err, "a.ogg has to change to wav first, because only ogg, wav can be read here. "+
		"The program ffmpeg does that, and it is not on this computer: install ffmpeg")
	_, _, err = recording.Prepare(t.Context(), path, recording.Limits{Reads: []string{"mp3"}, MaxBytes: 1 << 20})
	require.ErrorContains(t, err, "a.MP3 is 2 MB and has to get smaller first, because one call takes 1 MB")
}

func TestPrepare_NoRecording(t *testing.T) {
	dir := t.TempDir()
	for path, want := range map[string]string{
		filepath.Join(dir, "no.mp3"): "there is no file", dir: "is a folder", file(t, "a.mp3", 0, ""): "is empty",
	} {
		_, _, err := recording.Prepare(t.Context(), path, recording.Limits{Reads: []string{"mp3"}})
		require.ErrorContains(t, err, want)
	}
}

func TestPrepare_ConvertsAndCuts(t *testing.T) {
	log := fakeFFmpeg(t, "")
	path := file(t, "call.m4a", 2<<20, "")
	parts, done, err := recording.Prepare(t.Context(), path, recording.Limits{Reads: []string{"wav"}, Format: "wav"})
	require.NoError(t, err)
	require.Len(t, parts, 1)
	assert.Equal(t, "recording.wav", filepath.Base(parts[0].Path))
	require.FileExists(t, parts[0].Path)
	done()
	require.NoFileExists(t, parts[0].Path)

	// 50 minutes with at most 20 in one call: a cut in the silence, then at the limit.
	parts, done, err = recording.Prepare(t.Context(), path,
		recording.Limits{Reads: []string{"m4a"}, Format: "mp3", MaxBytes: 24 << 20, MaxSeconds: 1200})
	require.NoError(t, err)
	defer done()
	require.Len(t, parts, 3)
	assert.InDelta(t, 0, parts[0].Start, 0)
	assert.InDelta(t, 1100, parts[1].Start, 0)
	assert.InDelta(t, 2300, parts[2].Start, 0)
	said, err := os.ReadFile(log)
	require.NoError(t, err)
	assert.Contains(t, string(said), "-ss 1100.000 -t 1200.000 -i file:")
	assert.Contains(t, string(said), "-protocol_whitelist file,pipe")

	parts, done, err = recording.Prepare(t.Context(), path,
		recording.Limits{Reads: []string{"m4a"}, Format: "mp3", MaxSeconds: 3600})
	require.NoError(t, err)
	done()
	assert.Equal(t, []recording.Part{{Path: path}}, parts, "short enough")
	parts, done, err = recording.Prepare(t.Context(), path,
		recording.Limits{Reads: []string{"m4a"}, Format: "mp3", MaxBytes: 1 << 20})
	require.NoError(t, err)
	done()
	assert.Greater(t, len(parts), 3, "by size")
}

func TestPrepare_FFmpegFails(t *testing.T) {
	path := file(t, "a.m4a", 2<<20, "")
	for script, want := range map[string]string{
		`echo "Stream map '0:a:0' matches no streams." >&2; exit 1`: "a.m4a: it has no sound",
		`printf 'x\nInvalid data found\n' >&2; exit 1`:              "a.m4a: ffmpeg cannot read it: Invalid data found",
		`exit 3`: "a.m4a: ffmpeg: exit status 3",
	} {
		fakeFFmpeg(t, script)
		_, _, err := recording.Prepare(t.Context(), path, recording.Limits{Reads: []string{"wav"}, Format: "wav"})
		require.ErrorContains(t, err, want)
		_, _, err = recording.Prepare(t.Context(), path, recording.Limits{Reads: []string{"m4a"}, MaxSeconds: 5})
		require.ErrorContains(t, err, want)
	}
	fakeFFmpeg(t, "exit 0")
	_, _, err := recording.Prepare(
		t.Context(),
		path,
		recording.Limits{Reads: []string{"wav"}, Format: "mp3", MaxSeconds: 5},
	)
	require.ErrorContains(t, err, "does not say how long")
}
