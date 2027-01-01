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

package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/afero"

	"github.com/kdeps/kdeps/v3/pkg/notices"
)

// The built-in download of a model file, for a computer with no aria2c. The
// bytes go to <file>.part. <file>.part.resume says which file of the server
// they are from and how many of them are safe on the disk, so that a download
// that broke goes on from there, in the same call and in a later run of kdeps.
const (
	partSuffix   = ".part"
	resumeSuffix = ".resume"
	// downloadCheckpoint is how many bytes arrive between two notes in the
	// .resume file. A process that is killed loses at most this much.
	downloadCheckpoint = 32 << 20
	resumePerm         = 0o600
)

// downloadWaits are the waits before the tries that follow a broken
// connection. The count starts again when a try brings new bytes.
//
//nolint:gochecknoglobals // test-replaceable
var downloadWaits = []time.Duration{
	time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second,
}

// downloadStall is how long a connection may bring nothing before kdeps takes
// it for broken. After a change of network it can stay open for ever.
//
//nolint:gochecknoglobals // test-replaceable
var downloadStall = time.Minute

var errDownloadStalled = errors.New("the connection brought no more data")

// partNote is the content of the .resume file.
type partNote struct {
	URL string `json:"url"`
	// Version is the strong ETag of the file on the server, or its
	// Last-Modified date. Bytes of two versions never go in one file.
	Version string `json:"version"`
	Size    int64  `json:"size"`
	Done    int64  `json:"done"`
}

// httpDownload is one download of a model file without aria2c.
type httpDownload struct {
	dest string
	name string
	part string
	note partNote
	// locked is set when no other download can write part. Without it, part has
	// a name of its own and nothing is kept.
	locked bool
	// noRanges is set when the server sent the whole file for a part of it.
	noRanges bool
	// began is set when bytes of the file arrived in this call.
	began bool
}

// newHTTPDownload finds what an earlier download of rawURL to dest left.
func newHTTPDownload(rawURL, dest, name string, locked bool) *httpDownload {
	d := &httpDownload{dest: dest, name: name, part: dest + partSuffix, locked: locked}
	d.note.URL = rawURL
	if !locked {
		own := fmt.Sprintf("%d-%d-%s%s", os.Getpid(), time.Now().UnixNano(), filepath.Base(dest), partSuffix)
		d.part = filepath.Join(filepath.Dir(dest), own)
		return d
	}
	data, err := afero.ReadFile(AppFS, d.part+resumeSuffix)
	if err != nil {
		return d
	}
	var note partNote
	if json.Unmarshal(data, &note) != nil || note.URL != rawURL || note.Version == "" ||
		note.Done <= 0 || note.Done > note.Size {
		return d
	}
	// A part with fewer bytes than the note is not the file of the note.
	if info, statErr := AppFS.Stat(d.part); statErr == nil && info.Size() >= note.Done {
		d.note = note
	}
	return d
}

// downloadViaHTTP is the download without aria2c: it is not there, or it
// failed for a reason other than an interrupt.
func downloadViaHTTP(ctx context.Context, d *httpDownload) error {
	fails, best := 0, d.note.Done
	for {
		err := d.try(ctx)
		if err == nil {
			return d.finish()
		}
		if ctx.Err() != nil {
			return d.interrupted()
		}
		if d.note.Done > best {
			fails, best = 0, d.note.Done
		}
		if !d.began || !d.resumable() || !connectionBroke(err) {
			return err
		}
		if fails == len(downloadWaits) {
			return d.stopped(err)
		}
		wait := downloadWaits[fails]
		fails++
		fmt.Fprintln(progressOut, "  "+notices.Text("model.download_continues",
			"host", (&DownloadError{URL: d.note.URL}).Host(), "done", fmtBytes(d.note.Done), "wait", wait.String()))
		select {
		case <-ctx.Done():
			return d.interrupted()
		case <-time.After(wait):
		}
	}
}

func (d *httpDownload) interrupted() error {
	return fmt.Errorf("download of %s: %w", d.note.URL, ErrDownloadInterrupted)
}

// connectionBroke reports whether a new try can get past err: no answer, or a
// server that is busy or has a fault of its own.
func connectionBroke(err error) bool {
	var de *DownloadError
	if !errors.As(err, &de) {
		return false
	}
	return de.Status == 0 || de.Status == stdhttp.StatusTooManyRequests ||
		de.Status >= stdhttp.StatusInternalServerError
}

// stopped is the error of a download that ended before the whole file came.
// A status of the server says more, so it stays.
func (d *httpDownload) stopped(err error) error {
	var de *DownloadError
	if errors.As(err, &de) {
		if de.Status != 0 {
			return err
		}
		err = de.Err
	}
	kept := int64(0)
	if d.resumable() {
		kept = d.note.Done
	}
	return &DownloadError{
		URL: d.note.URL, Err: err, Stopped: true, Dir: filepath.Dir(d.dest), Size: d.note.Size, Kept: kept,
	}
}

// resumable reports whether the bytes of this download can be continued: the
// server said which version and how long the file is, and it sends parts.
func (d *httpDownload) resumable() bool {
	return d.locked && !d.noRanges && d.note.Version != "" && d.note.Size > 0
}

// try asks for the bytes that are not there yet, and writes them.
func (d *httpDownload) try(ctx context.Context) error {
	if d.note.Done > 0 && d.note.Done == d.note.Size {
		return nil
	}
	tryCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stall := time.AfterFunc(downloadStall, func() { cancel(errDownloadStalled) })
	defer stall.Stop()
	header := stdhttp.Header{}
	if d.note.Done > 0 {
		header.Set("Range", fmt.Sprintf("bytes=%d-", d.note.Done))
		header.Set("If-Range", d.note.Version)
	} else {
		stall.Stop() // a first answer can take its time, as there is nothing to go on from
	}
	resp, err := httpGet(tryCtx, d.note.URL, header)
	if err != nil {
		return &DownloadError{URL: d.note.URL, Err: stallCause(tryCtx, err)}
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == stdhttp.StatusOK:
		version := fileVersion(resp)
		if d.note.Done > 0 && version == d.note.Version {
			d.noRanges = true
		}
		d.note = partNote{URL: d.note.URL, Version: version, Size: max(resp.ContentLength, 0)}
	case d.note.Done > 0 && resp.StatusCode == stdhttp.StatusPartialContent && d.continues(resp):
	case d.note.Done > 0 && (resp.StatusCode == stdhttp.StatusPartialContent ||
		resp.StatusCode == stdhttp.StatusRequestedRangeNotSatisfiable):
		// Not the rest of our file: get the whole one.
		d.drop()
		return d.try(ctx)
	default:
		return &DownloadError{URL: d.note.URL, Status: resp.StatusCode}
	}
	body := &downloadBody{r: newProgressReader(resp.Body, d.note.Size, d.name).from(d.note.Done)}
	if d.resumable() {
		stall.Reset(downloadStall)
		body.stall = stall
	}
	d.began = true
	writeErr := d.write(body)
	if writeErr == nil {
		return nil
	}
	if body.err == nil || !d.resumable() {
		// A disk that is full or broken, or bytes that nothing can follow.
		size := d.note.Size
		d.drop()
		d.note.Size = size
	}
	return d.stopped(stallCause(tryCtx, writeErr))
}

// stallCause is err, or the stall that made kdeps end the connection.
func stallCause(ctx context.Context, err error) error {
	if errors.Is(context.Cause(ctx), errDownloadStalled) {
		return errDownloadStalled
	}
	return err
}

// continues reports whether resp has the bytes after ours, of the same file.
func (d *httpDownload) continues(resp *stdhttp.Response) bool {
	var first, last, size int64
	_, err := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &first, &last, &size)
	return err == nil && first == d.note.Done && size == d.note.Size && fileVersion(resp) == d.note.Version
}

// fileVersion is what tells two versions of a file on a server apart, or ""
// when the server does not say: a strong ETag, or else the date of the last
// change, when that is a second or more ago (RFC 9110, 8.8.2.2). The bytes of a
// compressed answer have other positions than those of the file.
func fileVersion(resp *stdhttp.Response) string {
	if resp.Uncompressed || resp.Header.Get("Content-Encoding") != "" {
		return ""
	}
	if tag := resp.Header.Get("ETag"); strings.HasPrefix(tag, `"`) {
		return tag
	}
	modified := resp.Header.Get("Last-Modified")
	changed, err := stdhttp.ParseTime(modified)
	if err != nil {
		return ""
	}
	sent, err := stdhttp.ParseTime(resp.Header.Get("Date"))
	if err != nil || sent.Sub(changed) < time.Second {
		return ""
	}
	return modified
}

// write puts body after the bytes that are there, and notes what is safe.
func (d *httpDownload) write(body *downloadBody) error {
	flags := os.O_CREATE | os.O_WRONLY
	if d.note.Done == 0 {
		// The old note must be gone before bytes of another file are there.
		d.forget()
		flags |= os.O_TRUNC
	}
	f, err := AppFS.OpenFile(d.part, flags, llamafileDownloadPerm)
	if err != nil {
		return fmt.Errorf("cannot create temp file %s: %w", d.part, err)
	}
	err = d.copyTo(f, body)
	if closeErr := closeDownloadFile(f); err == nil && closeErr != nil {
		return fmt.Errorf("failed to close downloaded file: %w", closeErr)
	}
	return err
}

func (d *httpDownload) copyTo(f afero.File, body *downloadBody) error {
	// Bytes after the last note can be damaged, for example after a power cut.
	if err := f.Truncate(d.note.Done); err != nil {
		return fmt.Errorf("download write failed: %w", err)
	}
	if _, err := f.Seek(d.note.Done, io.SeekStart); err != nil {
		return fmt.Errorf("download write failed: %w", err)
	}
	for {
		n, err := io.CopyN(f, body, downloadCheckpoint)
		d.note.Done += n
		ended := errors.Is(err, io.EOF) && body.err == nil
		if err != nil && !ended && body.err == nil {
			return fmt.Errorf("download write failed: %w", err)
		}
		if d.note.Size > 0 && d.note.Done > d.note.Size {
			return fmt.Errorf("download write failed: more than the %d bytes of the file came", d.note.Size)
		}
		d.remember(f)
		switch {
		case body.err != nil:
			return body.err
		case ended && d.note.Size > 0 && d.note.Done < d.note.Size:
			body.err = io.ErrUnexpectedEOF
			return body.err
		case ended:
			return nil
		}
	}
}

// remember notes how much of the file is there, once the disk has it. On a
// disk that cannot say so, the older note stays true.
func (d *httpDownload) remember(f afero.File) {
	if !d.resumable() || d.note.Done == 0 || f.Sync() != nil {
		return
	}
	data, _ := json.Marshal(d.note) // strings and numbers: it cannot fail
	_ = afero.WriteFile(AppFS, d.part+resumeSuffix, data, resumePerm)
}

func (d *httpDownload) forget() { _ = AppFS.Remove(d.part + resumeSuffix) }

// drop removes what is there, so the next try gets the whole file.
func (d *httpDownload) drop() {
	d.forget()
	_ = AppFS.Remove(d.part)
	d.note = partNote{URL: d.note.URL}
}

// finish gives the complete file its name.
func (d *httpDownload) finish() error {
	// A stopped aria2c download leaves a partial file at dest. fileflow.Move
	// does not replace a different file: it picks a new name (dest-1). Remove
	// the partial file first, and fail if the move still names another path.
	_ = AppFS.Remove(d.dest)
	moved, err := fileflowMoveFunc(d.part, d.dest)
	if err == nil && moved != d.dest {
		_ = AppFS.Remove(moved)
		err = fmt.Errorf("%s exists", d.dest)
	}
	if err != nil {
		d.drop()
		return d.stopped(fmt.Errorf("failed to move downloaded file: %w", err))
	}
	d.forget()
	_ = AppFS.Remove(d.dest + ".tmp") // what a killed kdeps 3.48 or older left
	return nil
}

// downloadBody is the answer of the server. It keeps its own error, so that a
// connection that broke is not taken for a disk that did.
type downloadBody struct {
	r     io.Reader
	err   error
	stall *time.Timer
}

func (b *downloadBody) Read(p []byte) (int, error) {
	n, err := b.r.Read(p)
	if n > 0 && b.stall != nil {
		b.stall.Reset(downloadStall)
	}
	if err != nil && !errors.Is(err, io.EOF) {
		b.err = err
	}
	return n, err
}
