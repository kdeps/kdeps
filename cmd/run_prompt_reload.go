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
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// promptReload gives the prompt of kdeps run --dev the workflow as it is on
// disk. It looks when the user sends a line: nothing runs between two lines.
type promptReload struct {
	path   string
	out    io.Writer
	seen   string // the files at the last look
	broken bool   // the last save did not load
	loaded func() // called after a save that loads; nil: nobody asks
}

func newPromptReload(path string, out io.Writer) *promptReload {
	r := &promptReload{path: path, out: out}
	r.seen = r.files()
	return r
}

// next returns the workflow after a save, and nil when nothing changed or when
// the save does not load: the prompt then keeps the last good one.
func (r *promptReload) next() *domain.Workflow {
	files := r.files()
	if files == r.seen {
		return nil
	}
	workflow, err := r.load()
	r.seen = r.files() // rendering .j2 files changes files too
	if err != nil {
		r.broken = true
		fmt.Fprintln(r.out, notices.Text("run.reload_failed", "error", strings.TrimSpace(err.Error())))
		if line := goBackLine(r.path); line != "" {
			fmt.Fprintln(r.out, "    "+line)
		}
		return nil
	}
	if r.loaded != nil {
		r.loaded()
	}
	if r.broken {
		fmt.Fprintln(r.out, notices.Text("run.reload_fixed"))
	} else {
		fmt.Fprintln(r.out, notices.Text("run.repl_reloaded"))
	}
	r.broken = false
	return workflow
}

func (r *promptReload) load() (*domain.Workflow, error) {
	if err := preprocessProjectDir(filepath.Dir(r.path)); err != nil {
		return nil, err
	}
	workflow, err := ParseWorkflowFile(r.path)
	if err != nil {
		return nil, err
	}
	return workflow, ValidateWorkflow(workflow)
}

// files lists the YAML files and templates of the project with their time and
// size. An agent that edits other files of its folder causes no reload.
func (r *promptReload) files() string {
	var list strings.Builder
	dir := filepath.Dir(r.path)
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, _ error) error {
		if d == nil { // the folder is gone, which is a change by itself
			return nil
		}
		if d.IsDir() {
			if path != dir && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".yaml", ".yml", ".j2":
		default:
			return nil
		}
		info, infoErr := d.Info()
		if errors.Is(infoErr, fs.ErrNotExist) || info == nil {
			return nil
		}
		fmt.Fprintln(&list, path, info.ModTime().Format(time.RFC3339Nano), info.Size())
		return nil
	})
	return list.String()
}
