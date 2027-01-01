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

package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// tarEnd is more than the empty blocks at the end of a tar file.
const tarEnd = 1 << 20

// ErrNotBackup means that a file is not one that kdeps backup wrote.
var ErrNotBackup = errors.New("this is not a file that kdeps backup wrote")

// Restored says what a restore did, or would do.
type Restored struct {
	Manifest Manifest
	// New and Replaced are files of ~/.kdeps; Same is the number of files that
	// had this content already.
	New, Replaced []string
	Same          int
	// OldFiles is the folder with the files that were replaced.
	OldFiles string
	// Moved are the notes whose folder is below another home folder now.
	Moved int
	// OldHome says that config.yaml still names the home folder of the backup.
	OldHome bool
}

// Read puts the backup in src into the kdeps folder root. It reads the whole
// backup first, so a broken file changes nothing. A file that is there with
// other content goes to a folder of its own and is not lost. home is the home
// folder of the person; with dry, Read changes nothing.
func Read(src io.Reader, root, home string, now time.Time, dry bool) (Restored, error) {
	if err := os.MkdirAll(root, dirPerm); err != nil {
		return Restored{}, err
	}
	stage, err := os.MkdirTemp(root, stagePrefix+"*")
	if err != nil {
		return Restored{}, err
	}
	defer os.RemoveAll(stage)
	m, names, err := unpack(src, stage)
	if err != nil {
		return Restored{}, err
	}
	out := Restored{Manifest: m, OldFiles: filepath.Join(root, OldFilesPrefix+now.Format("20060102-150405"))}
	if out.Moved, err = moveHome(stage, names, m.Home, home); err != nil {
		return out, err
	}
	if m.Home != "" && m.Home != home {
		settings, _ := os.ReadFile(filepath.Join(stage, "config.yaml"))
		out.OldHome = strings.Contains(string(settings), m.Home)
	}
	// One file that cannot go to its place stops all of them before the first.
	trial := out
	for _, name := range names {
		if err = trial.place(stage, root, name, true); err != nil {
			return out, err
		}
	}
	if dry {
		return trial, nil
	}
	for _, name := range names {
		if err = out.place(stage, root, name, false); err != nil {
			return out, err
		}
	}
	return out, nil
}

// unpack writes the files of a backup to dir and returns their names.
func unpack(src io.Reader, dir string) (Manifest, []string, error) {
	var m Manifest
	gz, err := gzip.NewReader(src)
	if err != nil {
		return m, nil, ErrNotBackup
	}
	in, err := os.OpenRoot(dir) // no name in the backup can lead out of dir
	if err != nil {
		return m, nil, err
	}
	defer in.Close()
	tr := tar.NewReader(gz)
	head, err := tr.Next()
	if err != nil || head.Name != manifestName || json.NewDecoder(tr).Decode(&m) != nil {
		return m, nil, ErrNotBackup
	}
	if m.Format > format {
		return m, nil, fmt.Errorf(
			"kdeps %s wrote this backup in a newer format: update kdeps (kdeps upgrade --self)", m.Version)
	}
	var names []string
	for {
		head, err = tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return m, nil, fmt.Errorf("the backup is damaged: %w", err)
		}
		name, ok := strings.CutPrefix(head.Name, filesPrefix)
		if !ok || head.Typeflag != tar.TypeReg || skipped(name) {
			continue
		}
		file := filepath.FromSlash(name)
		if !filepath.IsLocal(file) {
			return m, nil, fmt.Errorf("the backup is damaged: %s leads out of the kdeps folder", name)
		}
		if err = unpackFile(in, file, tr, head); err != nil {
			return m, nil, fmt.Errorf("the backup is damaged: %w", err)
		}
		names = append(names, name)
	}
	// Reads the checksum at the end.
	if _, err = io.CopyN(io.Discard, gz, tarEnd); !errors.Is(err, io.EOF) {
		return m, nil, fmt.Errorf("the backup is damaged: %w", err)
	}
	return m, names, nil
}

func unpackFile(in *os.Root, name string, from io.Reader, head *tar.Header) error {
	if err := in.MkdirAll(filepath.Dir(name), dirPerm); err != nil {
		return err
	}
	f, err := in.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, filePerm|head.FileInfo().Mode().Perm()&0o100)
	if err != nil {
		return err
	}
	_, err = io.CopyN(f, from, head.Size)
	return errors.Join(err, f.Close(), in.Chtimes(name, head.ModTime, head.ModTime))
}

// place moves the file name from stage to root.
func (r *Restored) place(stage, root, name string, dry bool) error {
	from, to := filepath.Join(stage, filepath.FromSlash(name)), filepath.Join(root, filepath.FromSlash(name))
	_, err := os.Lstat(to)
	there := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err // such as a file where the backup has a folder
	}
	if there {
		same, sameErr := sameContent(from, to)
		if sameErr != nil {
			return sameErr
		}
		if same {
			r.Same++
			return nil
		}
		r.Replaced = append(r.Replaced, name)
	} else {
		r.New = append(r.New, name)
		if err = folderFor(to); err != nil {
			return err
		}
	}
	if dry {
		return nil
	}
	if there {
		for _, end := range append(companions(), "") {
			if err = moveFile(to+end, filepath.Join(r.OldFiles, filepath.FromSlash(name))+end); err != nil {
				return err
			}
		}
	}
	return moveFile(from, to)
}

// folderFor reports a file that is where the path needs a folder. Windows says
// of a path below a file only that it is not there.
func folderFor(path string) error {
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		info, err := os.Stat(dir)
		if err == nil && !info.IsDir() {
			return fmt.Errorf("%s is a file here and a folder in the backup: move it away", dir)
		}
		if err == nil || dir == filepath.Dir(dir) {
			return nil
		}
	}
}

// moveFile renames a file, when it is there, into a folder that it makes.
func moveFile(from, to string) error {
	if _, err := os.Lstat(from); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(to), dirPerm); err != nil {
		return err
	}
	return os.Rename(from, to)
}

func sameContent(a, b string) (bool, error) {
	one, err := os.ReadFile(a)
	if err != nil {
		return false, err
	}
	if info, statErr := os.Stat(b); statErr == nil && info.IsDir() {
		return false, fmt.Errorf("%s is a folder here and a file in the backup: move it away", b)
	}
	two, err := os.ReadFile(b)
	if errors.Is(err, fs.ErrNotExist) { // a dead link
		return false, nil
	}
	return bytes.Equal(one, two), err
}

// moveHome puts the new home folder in the cards of the projects. A card names
// the folder that a memory belongs to, and on another computer that folder is
// below another home folder.
func moveHome(stage string, names []string, before, now string) (int, error) {
	if before == "" || before == now {
		return 0, nil
	}
	moved := 0
	for _, name := range names {
		if ok, _ := path.Match("notes/projects/*/*.md", name); !ok {
			continue
		}
		file := filepath.Join(stage, filepath.FromSlash(name))
		data, err := os.ReadFile(file)
		if err != nil {
			return moved, err
		}
		lines := strings.Split(string(data), "\n")
		changed := false
		for i, line := range lines {
			next := strings.ReplaceAll(line, " "+before+string(filepath.Separator), " "+now+string(filepath.Separator))
			if strings.HasPrefix(line, "|") && next != line {
				lines[i], changed = next, true
			}
		}
		if !changed {
			continue
		}
		if err = os.WriteFile(file, []byte(strings.Join(lines, "\n")), filePerm); err != nil {
			return moved, err
		}
		moved++
	}
	return moved, nil
}
