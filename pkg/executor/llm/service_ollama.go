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

//nolint:mnd // timeouts are documented inline
package llm

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// downloadOllamaModel downloads a model using Ollama. ctx cancels the pull.
func (s *ModelService) downloadOllamaModel(ctx context.Context, model string) error {
	kdeps_debug.Log("enter: downloadOllamaModel")
	if execCommandContext(ctx, "ollama", "show", model).Run() == nil {
		return nil // already there; a pull for each chat call asks the registry each time
	}
	s.logger.InfoContext(ctx, "downloading model with Ollama", "model", model)

	ctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
	defer cancel()

	cmd := execCommandContext(ctx, "ollama", "pull", model)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to download Ollama model %s: %w", model, err)
	}

	s.logger.InfoContext(ctx, "model downloaded successfully", "model", model)
	return nil
}

// serveOllamaModel starts Ollama server with the specified model.
func (s *ModelService) serveOllamaModel(ctx context.Context, model string, host string, port int) error {
	kdeps_debug.Log("enter: serveOllamaModel")
	s.logger.InfoContext(ctx, "starting Ollama server", "model", model, "host", host, "port", port)

	probeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if port == 0 {
		port = defaultPortForBackend(backendOllama)
	}
	testCmd := execCommandContext(probeCtx, "ollama", "list")
	if err := testCmd.Run(); err == nil {
		s.logger.InfoContext(ctx, "Ollama server already running")
		LeaseOllama(ctx, port) // kdeps started it: keep it up while this process lives
		return nil
	}

	if host != "" {
		if err := osSetenv("OLLAMA_HOST", fmt.Sprintf("%s:%d", host, port)); err != nil {
			s.logger.WarnContext(ctx, "failed to set OLLAMA_HOST environment variable", "error", err)
		}
	}

	if err := startOllamaFunc(ctx, host, port, ollamaStartTimeout); err != nil {
		s.logger.WarnContext(ctx, "failed to start Ollama server (may already be running)", "error", err)
		return nil
	}
	s.logger.InfoContext(ctx, "Ollama server started", "port", port)
	return nil
}

// startOllamaFunc starts ollama serve (test-replaceable).
//
//nolint:gochecknoglobals // test hook
var startOllamaFunc = StartOllama

// ollamaStartTimeout is how long a new Ollama has to answer.
const ollamaStartTimeout = 60 * time.Second

// OllamaModelEntry holds metadata for an installed Ollama model.
type OllamaModelEntry struct {
	Name string
}

// ListOllamaModels returns the names of models installed in the local Ollama
// instance. Runs `ollama list` and parses the output. Returns nil if Ollama
// is not installed or not running.
func ListOllamaModels(parent context.Context) []OllamaModelEntry {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()

	cmd := execCommandContext(ctx, "ollama", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	var entries []OllamaModelEntry
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "NAME") {
			continue
		}
		// Format: "name:tag    size    ..."
		if idx := strings.IndexAny(line, " \t"); idx > 0 {
			entries = append(entries, OllamaModelEntry{Name: line[:idx]})
		}
	}
	return entries
}
