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
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

const (
	defaultFolderEvery = 2 * time.Second
	minFolderEvery     = time.Second
)

// folderSource looks in a folder on a timer. Its watch starts a run for each
// file that is new or changed.
type folderSource struct {
	id     string
	path   string // absolute
	spec   *domain.ListenFolderSpec
	every  time.Duration
	logger *slog.Logger
	watch  *watch
	// last are the files of the look before this one. A file with another size
	// or time is still written.
	last map[string]any
}

func newFolderSource(spec *domain.ListenFolderSpec, id string, logger *slog.Logger) (*folderSource, error) {
	if err := spec.Check(); err != nil {
		return nil, fmt.Errorf("listen %s: %w", id, err)
	}
	every := defaultFolderEvery
	if spec.Every != "" {
		d, err := time.ParseDuration(spec.Every)
		if err != nil || d < minFolderEvery {
			return nil, fmt.Errorf("listen %s: folder.every %q: use a duration of 1s or more", id, spec.Every)
		}
		every = d
	}
	path, err := filepath.Abs(homePath(spec.Path))
	if err != nil {
		return nil, fmt.Errorf("listen %s: folder.path: %w", id, err)
	}
	return &folderSource{id: id, path: path, spec: spec, every: every, logger: logger}, nil
}

// homePath is path with the home folder of the person in place of ~/.
func homePath(path string) string {
	rest, ok := strings.CutPrefix(path, "~/")
	if !ok {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, rest)
}

// newFolderWatch is the watch of a folder listener. What it saw counts for the
// same folder and files only.
func newFolderWatch(spec, full domain.ListenSpec, id string, opts Options) *watch {
	path, err := filepath.Abs(homePath(full.Folder.Path))
	if err != nil {
		path = full.Folder.Path
	}
	of, _ := json.Marshal([]any{path, full.Folder.Match, full.Folder.Subfolders})
	first := cmp.Or(full.Folder.First, domain.ListenFirstRun)
	w := newWatch(id, string(of), statePath(opts.ProjectDir, id, eventWatch), first, opts.Out)
	w.waits = spec.Key == "" && spec.Delay == "" && spec.Debounce == ""
	return w
}

func (s *folderSource) run(ctx context.Context, emit emitFunc) error {
	tick := time.NewTicker(s.every)
	defer tick.Stop()
	trouble := ""
	for {
		err := s.look(ctx, emit)
		switch {
		case ctx.Err() != nil:
			return nil
		case err != nil && err.Error() != trouble:
			trouble = err.Error()
			s.logger.WarnContext(ctx, "listen: cannot look in the folder, kdeps tries again",
				"listener", s.id, "err", err)
		case err == nil && trouble != "":
			trouble = ""
			s.logger.InfoContext(ctx, "listen: the folder works again", "listener", s.id, "folder", s.path)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

// look compares the files that are complete with what the listener saw.
func (s *folderSource) look(ctx context.Context, emit emitFunc) error {
	files, err := s.files()
	if err != nil {
		return err
	}
	before := s.last
	s.last = make(map[string]any, len(files))
	for _, f := range files {
		s.last[f.name] = f.value
	}
	if before == nil {
		return nil // the next look knows which files are complete
	}
	complete := slices.DeleteFunc(files, func(f look) bool { return !sameFile(before[f.name], f.value) })
	return s.watch.compare(ctx, complete, emit)
}

func sameFile(a, b any) bool {
	x, known := a.(map[string]any)
	y, _ := b.(map[string]any)
	return known && x["size"] == y["size"] && x["modified"] == y["modified"]
}

// files are the files of the folder that count, the oldest first.
func (s *folderSource) files() ([]look, error) {
	var out []look
	err := filepath.WalkDir(s.path, func(path string, d fs.DirEntry, err error) error {
		switch {
		case path == s.path && err == nil && !d.IsDir():
			return fmt.Errorf("%s is a file: use file: to read its lines", s.path)
		case path == s.path:
			return err
		case d.IsDir() && (err != nil || !s.spec.Subfolders || strings.HasPrefix(d.Name(), ".")):
			return filepath.SkipDir
		case !d.IsDir() && s.counts(d.Name()):
			if f, ok := s.file(path); ok {
				out = append(out, f)
			}
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("the folder %s does not exist", s.path)
	}
	slices.SortStableFunc(out, func(a, b look) int {
		return cmp.Or(strings.Compare(modified(a), modified(b)), strings.Compare(a.name, b.name))
	})
	return out, err
}

// file is the file at path. A link counts as the file that it names. It reports
// false for one that is gone by now.
func (s *folderSource) file(path string) (look, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return look{}, false
	}
	name, err := filepath.Rel(s.path, path)
	if err != nil {
		return look{}, false
	}
	return fileLook(path, filepath.ToSlash(name), info), true
}

// modifiedFormat has nine digits for the fraction, so that texts sort as times.
const modifiedFormat = "2006-01-02T15:04:05.000000000Z07:00"

func modified(l look) string {
	state, _ := l.value.(map[string]any)
	text, _ := state["modified"].(string)
	return text
}

func fileLook(path, name string, info fs.FileInfo) look {
	at := info.ModTime().UTC()
	state := map[string]any{"size": float64(info.Size()), "modified": at.Format(modifiedFormat)}
	return look{name: name, value: state, event: Event{
		"path": path, "name": name, "size": info.Size(), "modified": at.Format(time.RFC3339),
	}}
}

// unfinished are the ends of the names that programs give to a file which they
// still write.
func unfinished() []string {
	return []string{".part", ".partial", ".crdownload", ".download", ".tmp", ".swp", "~"}
}

// counts reports whether a file with this name starts runs. Hidden files, lock
// files of office programs and unfinished downloads do not.
func (s *folderSource) counts(name string) bool {
	name = strings.ToLower(name)
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "~$") ||
		slices.ContainsFunc(unfinished(), func(end string) bool { return strings.HasSuffix(name, end) }) {
		return false
	}
	return len(s.spec.Match) == 0 || slices.ContainsFunc(s.spec.Match, func(pattern string) bool {
		ok, _ := filepath.Match(strings.ToLower(pattern), name)
		return ok
	})
}
