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

package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kdeps/kdeps/v3/pkg/datadir"
	"github.com/kdeps/kdeps/v3/pkg/infra/filelock"
)

// Running kdeps processes advertise their kdeps API in one file each, so
// kdeps approve can reach a run that waits for a person, and kdeps running and
// kdeps stop find the agents of this computer.
const (
	advertiseDir     = "run"
	advertisePrefix  = "api-"
	advertiseSuffix  = ".json"
	advertiseDirPerm = 0o700
	advertisePerm    = 0o600
	probeTimeout     = 2 * time.Second
)

// The modes of a run.
const (
	ModeDev  = "dev"  // kdeps run --dev
	ModeApp  = "app"  // --mcp and --a2a: an app started it
	ModeTask = "task" // it ends by itself
	ModeChat = "chat" // a prompt in a terminal
)

// Endpoint is the kdeps API of one running kdeps process.
type Endpoint struct {
	PID     int       `json:"pid"`
	Addr    string    `json:"addr"`
	Token   string    `json:"token"`
	Dir     string    `json:"dir"`
	Started time.Time `json:"started"`
	// Name is the name of the workflow or agency. It is empty for a run of one
	// task and for a kdeps of 3.49.0 or older.
	Name string `json:"name,omitempty"`
	// Project is the file that runs: a workflow.yaml, an agency or a package.
	Project string `json:"project,omitempty"`
	// URL is the address of the server; empty with no server.
	URL string `json:"url,omitempty"`
	// Ready is set when the agent takes requests or events.
	Ready bool `json:"ready,omitempty"`
	// Mode is what the run is for, when it is not a server or a listener that
	// waits for work: see the Mode constants.
	Mode string `json:"mode,omitempty"`
	// Worker is set for the process that a kdeps run starts for its workflow
	// (deploy.scale): that kdeps run is the one to stop.
	Worker bool `json:"worker,omitempty"`
	// Log is the file with the output of an agent in the background.
	Log string `json:"log,omitempty"`

	file string
}

// Addr is the address the server listens on.
func (s *Server) Addr() string { return s.addr }

// AdvertiseDir is where running kdeps processes advertise their kdeps API:
// ~/.kdeps/run.
func AdvertiseDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return datadir.Temp("kdeps-run")
	}
	return filepath.Join(home, ".kdeps", advertiseDir)
}

// Advertise writes the address and token of s to a file only the user can
// read. dir is the folder the process runs in. The caller calls the function
// that Advertise returns when the process ends, to remove the file. Files of
// processes that were killed go away too.
func Advertise(ctx context.Context, s *Server, dir string) (func(), error) {
	if s == nil {
		return nil, errors.New("api: no server to advertise")
	}
	root := AdvertiseDir()
	if err := os.MkdirAll(root, advertiseDirPerm); err != nil {
		return nil, fmt.Errorf("api: advertise: %w", err)
	}
	ep := Endpoint{PID: os.Getpid(), Addr: s.addr, Token: s.token, Dir: dir, Started: time.Now().UTC()}
	data, err := json.Marshal(ep)
	if err != nil {
		return nil, fmt.Errorf("api: advertise: %w", err)
	}
	file := advertisedFile(ep.PID)
	if err = os.WriteFile(file, data, advertisePerm); err != nil {
		return nil, fmt.Errorf("api: advertise: %w", err)
	}
	go Endpoints(ctx) // removes the files of processes that are gone
	return func() {
		describing.Lock() // a change in progress would put the file back
		defer describing.Unlock()
		_ = filelock.Remove(file)
	}, nil
}

func advertisedFile(pid int) string {
	return filepath.Join(AdvertiseDir(), advertisePrefix+strconv.Itoa(pid)+advertiseSuffix)
}

// describing keeps two parts of this process, such as its server and its
// listeners, from writing over the change of each other.
//
//nolint:gochecknoglobals // one file for each process
var describing sync.Mutex

// Describe changes what this process advertises, such as its name when the
// workflow is read. It does nothing in a process that does not advertise.
func Describe(change func(ep *Endpoint)) error {
	describing.Lock()
	defer describing.Unlock()
	file := advertisedFile(os.Getpid())
	data, err := filelock.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("api: advertise: %w", err)
	}
	var ep Endpoint
	if err = json.Unmarshal(data, &ep); err != nil {
		return fmt.Errorf("api: advertise: %w", err)
	}
	change(&ep)
	if data, err = json.Marshal(ep); err != nil {
		return fmt.Errorf("api: advertise: %w", err)
	}
	// Another kdeps can read the file now: it gets the old one or the new one.
	next := file + ".new"
	if err = os.WriteFile(next, data, advertisePerm); err != nil {
		return fmt.Errorf("api: advertise: %w", err)
	}
	if err = filelock.Rename(next, file); err != nil {
		_ = os.Remove(next)
		return fmt.Errorf("api: advertise: %w", err)
	}
	return nil
}

// Endpoints lists the kdeps APIs that running kdeps processes advertise. A
// file whose process is gone is removed.
func Endpoints(ctx context.Context) []Endpoint { return endpoints(ctx, false) }

// Running is Endpoints with the processes that are too busy to answer.
func Running(ctx context.Context) []Endpoint { return endpoints(ctx, true) }

func endpoints(ctx context.Context, busy bool) []Endpoint {
	root := AdvertiseDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []Endpoint
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, advertisePrefix) || !strings.HasSuffix(name, advertiseSuffix) {
			continue
		}
		file := filepath.Join(root, name)
		data, rErr := filelock.ReadFile(file)
		if rErr != nil {
			continue
		}
		var ep Endpoint
		if json.Unmarshal(data, &ep) != nil || ep.Addr == "" {
			continue
		}
		ep.file = file
		if alive, gone := ep.probe(ctx); !alive {
			if gone {
				_ = os.Remove(file)
			}
			if gone || !busy {
				continue
			}
		}
		out = append(out, ep)
	}
	return out
}

// probe asks ep for an answer. gone means that no kdeps listens there any more;
// a process that is only too busy to answer in time is not gone.
func (ep Endpoint) probe(ctx context.Context) (bool, bool) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+ep.Addr+"/api", nil)
	if err != nil {
		return false, true
	}
	req.Header.Set("Authorization", "Bearer "+ep.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, ctx.Err() == nil
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	answers := resp.StatusCode == http.StatusOK
	return answers, !answers
}

// Gone reports whether the process of ep ended.
func (ep Endpoint) Gone(ctx context.Context) bool {
	_, gone := ep.probe(ctx)
	return gone
}

// ErrNoStop is a kdeps that is too old to stop over its kdeps API.
var ErrNoStop = errors.New("this kdeps cannot be stopped over its kdeps API")

// Stop asks the process of ep to stop. It finishes the requests in progress
// first; with now it ends them. Stop does not wait for the end.
func (ep Endpoint) Stop(ctx context.Context, now bool) error {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	target := "http://" + ep.Addr + stopPath
	if now {
		target += "?now=true"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Transport: &bearerTransport{token: ep.Token}}).Do(req)
	if err != nil {
		return err
	}
	_ = resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusNotFound, http.StatusNotImplemented:
		return ErrNoStop
	}
	return fmt.Errorf("the kdeps API answered %s", resp.Status)
}

// Call calls tool name on the kdeps API of ep.
func (ep Endpoint) Call(ctx context.Context, name string, args map[string]any) (string, error) {
	client := &http.Client{Transport: &bearerTransport{token: ep.Token}}
	target := "http://" + ep.Addr + toolsPrefix + "/" + url.PathEscape(name) + "/call"
	return callRoute(WithClient(ctx, client), name, target, args)
}

type bearerTransport struct{ token string }

func (t *bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+t.token)
	return http.DefaultTransport.RoundTrip(r)
}
