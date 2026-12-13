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

package config

import (
	"fmt"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/assets"
)

// The executor defaults are the "executors" item of the "defaults" asset set.
const (
	defaultsSet  = "defaults"
	defaultsItem = "executors"
)

//nolint:gochecknoinits // registers the executor defaults as a versioned asset set
func init() {
	assets.Register(defaultsSet, assets.Spec{
		Validate: func(data []byte, _ string) error { return yaml.Unmarshal(data, &ExecutorDefaults{}) },
		Required: []string{defaultsItem, "shell"},
	})
}

// readDefaults returns the executor defaults file (test-replaceable).
//
//nolint:gochecknoglobals // test-replaceable
var readDefaults = func() ([]byte, error) {
	return assets.Open(defaultsSet).ReadFile(defaultsSet + "/" + defaultsItem + ".yaml")
}

// ExecutorDefaults holds the default values for executors.
type ExecutorDefaults struct {
	Chat         ChatExecutorDefaults   `yaml:"chat"`
	HTTP         HTTPExecutorDefaults   `yaml:"http"`
	Python       PythonExecutorDefaults `yaml:"python"`
	Exec         ExecExecutorDefaults   `yaml:"exec"`
	Embedding    EmbeddingDefaults      `yaml:"embedding"`
	VectorStore  VectorStoreDefaults    `yaml:"vector_store"`
	SessionStore SessionStoreDefaults   `yaml:"session_store"`
	Scale        ScaleDefaults          `yaml:"scale"`
	Listen       ListenDefaults         `yaml:"listen"`
	Models       ModelDefaults          `yaml:"models"`
	Idempotency  IdempotencyDefaults    `yaml:"idempotency"`
	Runs         RunsDefaults           `yaml:"runs"`
	Approval     ApprovalDefaults       `yaml:"approval"`
}

// ApprovalDefaults holds the step approval defaults.
type ApprovalDefaults struct {
	Timeout string `yaml:"timeout"`
}

// TimeoutDuration parses how long a step waits for its approval.
func (a *ApprovalDefaults) TimeoutDuration() time.Duration {
	return parseDurationOrDefault(a.Timeout, 24*time.Hour) //nolint:mnd // fallback
}

// RunsDefaults holds the run status defaults.
type RunsDefaults struct {
	TTL string `yaml:"ttl"`
}

// TTLDuration parses how long kdeps keeps the state and result of a run.
func (r *RunsDefaults) TTLDuration() time.Duration {
	return parseDurationOrDefault(r.TTL, 24*time.Hour) //nolint:mnd // fallback
}

// IdempotencyDefaults holds the idempotency key defaults.
type IdempotencyDefaults struct {
	TTL          string `yaml:"ttl"`
	MaxBodyBytes int64  `yaml:"max_body_bytes"`
}

// TTLDuration parses how long kdeps keeps a key and its result.
func (i *IdempotencyDefaults) TTLDuration() time.Duration {
	return parseDurationOrDefault(i.TTL, 24*time.Hour) //nolint:mnd // fallback
}

// BodyLimit is the largest response kdeps stores for a key; a larger one
// is not stored, so its key runs again.
func (i *IdempotencyDefaults) BodyLimit() int64 {
	if i.MaxBodyBytes <= 0 {
		return 1 << 20 //nolint:mnd // fallback: 1 MiB
	}
	return i.MaxBodyBytes
}

// ModelDefaults holds the local model server lifetime defaults.
type ModelDefaults struct {
	Linger   string `yaml:"linger"`
	Idle     string `yaml:"idle"`
	Parallel int    `yaml:"parallel"`
}

// ListenDefaults holds the deploy.input.listen defaults.
type ListenDefaults struct {
	Drain    string `yaml:"drain"`
	BatchMax int    `yaml:"batch_max"`
}

// MaxBatch is the most items one webhook POST can fan out to.
func (l *ListenDefaults) MaxBatch() int {
	if l.BatchMax <= 0 {
		return 1000 //nolint:mnd // fallback
	}
	return l.BatchMax
}

// ScaleDefaults holds the kdeps run scale-to-zero defaults.
type ScaleDefaults struct {
	Idle              string `yaml:"idle"`
	StartTimeout      string `yaml:"start_timeout"`
	FirstStartTimeout string `yaml:"first_start_timeout"`
}

// ChatExecutorDefaults holds default values for LLM chat execution.
type ChatExecutorDefaults struct {
	Timeout       string `yaml:"timeout"`
	ContextLength int    `yaml:"context_length"`
	Streaming     bool   `yaml:"streaming"`
}

// HTTPExecutorDefaults holds default values for HTTP client execution.
type HTTPExecutorDefaults struct {
	Timeout         string `yaml:"timeout"`
	FollowRedirects bool   `yaml:"follow_redirects"`
}

// PythonExecutorDefaults holds default values for Python script execution.
type PythonExecutorDefaults struct {
	Timeout string `yaml:"timeout"`
}

// ExecExecutorDefaults holds default values for shell command execution.
type ExecExecutorDefaults struct {
	Timeout string `yaml:"timeout"`
}

// EmbeddingDefaults holds default values for embedding execution.
type EmbeddingDefaults struct {
	DBPath     string `yaml:"db_path"`
	Collection string `yaml:"collection"`
	Limit      int    `yaml:"limit"`
}

// SessionStoreDefaults holds default names for the agent session store.
type SessionStoreDefaults struct {
	MongoDBDatabase   string `yaml:"mongodb_database"`
	MongoDBCollection string `yaml:"mongodb_collection"`
}

// VectorStoreDefaults holds default values for vector store execution.
type VectorStoreDefaults struct {
	TopK            int    `yaml:"top_k"`
	ChromaURL       string `yaml:"chroma_url"`
	RedisURL        string `yaml:"redis_url"`
	MongoDBDatabase string `yaml:"mongodb_database"`
}

//nolint:gochecknoglobals // package-level cache of the first successful load
var (
	defaultsMu     sync.Mutex
	parsedDefaults *ExecutorDefaults
)

func parseDurationOrDefault(raw string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}

// GetDefaults returns the executor defaults from the defaults asset set. It
// never returns nil: when the set is missing or broken it returns zero
// values (each accessor then uses its own fallback) with the error. Only a
// successful load is cached, so a later call sees assets installed since.
//
//kdeps:flow defaults: a resource without a timeout (or another default) runs > [the executor defaults fill it in] > the executor runs the resource
func GetDefaults() (*ExecutorDefaults, error) {
	defaultsMu.Lock()
	defer defaultsMu.Unlock()
	if parsedDefaults != nil {
		return parsedDefaults, nil
	}
	data, err := readDefaults()
	if err != nil {
		return &ExecutorDefaults{}, fmt.Errorf("read executor defaults (run kdeps upgrade): %w", err)
	}
	var d ExecutorDefaults
	if err = yaml.Unmarshal(data, &d); err != nil {
		return &ExecutorDefaults{}, fmt.Errorf("parse executor defaults: %w", err)
	}
	parsedDefaults = &d
	return parsedDefaults, nil
}

// TimeoutDuration parses the chat timeout string into a time.Duration.
func (c *ChatExecutorDefaults) TimeoutDuration() time.Duration {
	return parseDurationOrDefault(c.Timeout, 60*time.Second) //nolint:mnd // fallback
}

// TimeoutDuration parses the HTTP timeout string into a time.Duration.
func (h *HTTPExecutorDefaults) TimeoutDuration() time.Duration {
	return parseDurationOrDefault(h.Timeout, 30*time.Second) //nolint:mnd // fallback
}

// TimeoutDuration parses the Python timeout string into a time.Duration.
func (p *PythonExecutorDefaults) TimeoutDuration() time.Duration {
	return parseDurationOrDefault(p.Timeout, 60*time.Second) //nolint:mnd // fallback
}

// TimeoutDuration parses the Exec timeout string into a time.Duration.
func (e *ExecExecutorDefaults) TimeoutDuration() time.Duration {
	return parseDurationOrDefault(e.Timeout, 30*time.Second) //nolint:mnd // fallback
}

// IdleDuration parses the idle time after which kdeps run stops its worker.
func (s *ScaleDefaults) IdleDuration() time.Duration {
	return parseDurationOrDefault(s.Idle, 5*time.Minute) //nolint:mnd // fallback
}

// DrainDuration parses how long queued and running listener events have to
// finish after a stop.
func (l *ListenDefaults) DrainDuration() time.Duration {
	return parseDurationOrDefault(l.Drain, 60*time.Second) //nolint:mnd // fallback
}

// LingerDuration parses how long a model server outlives its last user.
func (m *ModelDefaults) LingerDuration() time.Duration {
	return parseDurationOrDefault(m.Linger, 10*time.Second) //nolint:mnd // fallback
}

// IdleDuration parses how long a model server waits for a request; 0 = never.
func (m *ModelDefaults) IdleDuration() time.Duration {
	return parseDurationOrDefault(m.Idle, 30*time.Minute) //nolint:mnd // fallback
}

// Slots returns how many requests a local model server works on at once;
// 0 = the server's own default.
func (m *ModelDefaults) Slots() int {
	return max(m.Parallel, 0)
}

// FirstStartTimeoutDuration parses how long kdeps run waits for the first
// worker: it can download and start a local model before it opens its port.
func (s *ScaleDefaults) FirstStartTimeoutDuration() time.Duration {
	return parseDurationOrDefault(s.FirstStartTimeout, 30*time.Minute) //nolint:mnd // fallback
}

// StartTimeoutDuration parses how long kdeps run waits for a woken worker.
func (s *ScaleDefaults) StartTimeoutDuration() time.Duration {
	return parseDurationOrDefault(s.StartTimeout, 60*time.Second) //nolint:mnd // fallback
}
