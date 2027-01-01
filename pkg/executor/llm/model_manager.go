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
	"errors"
	"log/slog"
	"sync/atomic"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

// ModelManager manages model download and serving based on chat configuration.
type ModelManager struct {
	service     ModelServiceInterface
	logger      *slog.Logger
	offlineMode atomic.Bool // set per workflow run; parallel resources read it
}

// NewModelManagerFromService creates a new model manager from an existing service.
func NewModelManagerFromService(service *ModelService) *ModelManager {
	kdeps_debug.Log("enter: NewModelManagerFromService")
	return &ModelManager{
		service: service,
		logger:  slog.Default(),
	}
}

// NewModelManagerFromServiceInterface creates a new model manager from a service interface.
// This allows injecting mock services for testing.
func NewModelManagerFromServiceInterface(service ModelServiceInterface) *ModelManager {
	kdeps_debug.Log("enter: NewModelManagerFromServiceInterface")
	return &ModelManager{
		service: service,
		logger:  slog.Default(),
	}
}

// SetOfflineMode sets the offline mode flag.
func (m *ModelManager) SetOfflineMode(offline bool) {
	kdeps_debug.Log("enter: SetOfflineMode")
	m.offlineMode.Store(offline)
}

// EnsureModel ensures a model is downloaded and served for the given chat configuration.
// This method is called automatically before LLM execution if model manager is configured.
func (m *ModelManager) EnsureModel(ctx context.Context, config *domain.ChatConfig) error {
	kdeps_debug.Log("enter: EnsureModel")
	if config == nil || config.Model == "" {
		return nil
	}
	backend := resolveBackend(config)
	host, port := resolveModelHostPort(config, backend)
	if servedElsewhere(config, backend, host) {
		return nil
	}

	if backend == BackendFile {
		if IsPybotModel(config.Model) {
			return m.servePybotIfNeeded(ctx, config, port)
		}
		if err := m.downloadModelIfOnline(ctx, backend, config.Model); err != nil {
			return err
		}
		return m.serveFileModelIfNeeded(ctx, config, port)
	}

	if backend == BackendGGUF {
		if err := m.downloadModelIfOnline(ctx, backend, config.Model); err != nil {
			return err
		}
		return m.serveGGUFModelIfNeeded(ctx, config, port)
	}

	if backend == backendOllama {
		// "ollama pull" asks the server to download, so the server starts first.
		m.serveBackendModel(ctx, backend, config.Model, host, port)
	}
	if err := m.downloadModelIfOnline(ctx, backend, config.Model); err != nil {
		m.logger.WarnContext(ctx, "model download failed", "backend", backend, "model", config.Model, "error", err)
	}
	if backend != backendOllama {
		m.serveBackendModel(ctx, backend, config.Model, host, port)
	}
	return nil
}

// servedElsewhere reports whether a base URL points at a server that kdeps
// does not start: any for the file and gguf backends, one on another machine
// for ollama.
func servedElsewhere(config *domain.ChatConfig, backend, host string) bool {
	switch backend {
	case BackendFile, BackendGGUF:
		_, baseURL := resolveBackendAndBaseURL(config)
		return baseURL != ""
	case backendOllama:
		return !IsLoopbackHost(host)
	}
	return false
}

// WarmModel downloads and starts the local server of a file-backend model,
// so the first chat request does not wait for it. A later chat request in
// the same process reuses the running server.
func WarmModel(ctx context.Context, model string) error {
	kdeps_debug.Log("enter: WarmModel")
	config := &domain.ChatConfig{Model: model, Backend: BackendFile}
	if err := NewModelManagerFromService(NewModelService(ctx, nil)).EnsureModel(ctx, config); err != nil {
		return err
	}
	if config.BaseURL == "" {
		return errors.New("the local model server did not start")
	}
	return nil
}

// DownloadModel downloads a model for the specified backend.
func (m *ModelManager) DownloadModel(ctx context.Context, backend, model string) error {
	kdeps_debug.Log("enter: DownloadModel")
	return m.service.DownloadModel(ctx, backend, model)
}

// ServeModel serves a model with the specified backend.
func (m *ModelManager) ServeModel(ctx context.Context, backend, model string, host string, port int) error {
	kdeps_debug.Log("enter: ServeModel")
	return m.service.ServeModel(ctx, backend, model, host, port)
}
