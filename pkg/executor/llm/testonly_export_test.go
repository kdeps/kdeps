package llm

import (
	"context"
	"log/slog"

	tiktoken "github.com/pkoukk/tiktoken-go"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
)

// resetTokenEncodingCache clears the cache so tests can swap
// tikTokenGetEncoding without a previously cached encoding masking the swap.
func resetTokenEncodingCache() {
	tokenEncMu.Lock()
	tokenEncCache = map[string]*tiktoken.Tiktoken{}
	tokenEncFailed = map[string]tokenEncFailure{}
	tokenEncMu.Unlock()
}

// ClearResponseCache evicts all cached LLM responses. Useful in tests.
func ClearResponseCache() {
	responseCacheMu.Lock()
	defer responseCacheMu.Unlock()
	responseBackend = nil
}

// NewGGUFManagerWithDir creates a GGUFManager with a custom cache directory.
func NewGGUFManagerWithDir(logger *slog.Logger, dir string) *GGUFManager {
	kdeps_debug.Log("enter: NewGGUFManagerWithDir")
	if logger == nil {
		logger = slog.Default()
	}
	return &GGUFManager{logger: logger, modelsDir: dir}
}

// NewModelManager creates a new model manager.
func NewModelManager(ctx context.Context, logger *slog.Logger) *ModelManager {
	kdeps_debug.Log("enter: NewModelManager")
	if logger == nil {
		logger = slog.Default()
	}
	return &ModelManager{
		service: NewModelService(ctx, logger),
		logger:  logger,
	}
}

// NewModelManagerWithOfflineMode creates a new model manager with offline mode setting.
func NewModelManagerWithOfflineMode(ctx context.Context, logger *slog.Logger, offlineMode bool) *ModelManager {
	kdeps_debug.Log("enter: NewModelManagerWithOfflineMode")
	if logger == nil {
		logger = slog.Default()
	}
	m := &ModelManager{
		service: NewModelService(ctx, logger),
		logger:  logger,
	}
	m.offlineMode.Store(offlineMode)
	return m
}

// NewAdapterWithModelService creates a new LLM executor adapter with a custom model service.
// This is primarily used for testing to inject mock services.
func NewAdapterWithModelService(ollamaURL string, modelService ModelServiceInterface) *Adapter {
	kdeps_debug.Log("enter: NewAdapterWithModelService")
	adapter := &Adapter{
		executor:     NewExecutor(ollamaURL),
		modelService: modelService,
	}
	wireModelManager(adapter, modelService)
	return adapter
}

// NewLlamafileManagerWithDir creates a LlamafileManager with a custom cache directory.
func NewLlamafileManagerWithDir(logger *slog.Logger, dir string) *LlamafileManager {
	kdeps_debug.Log("enter: NewLlamafileManagerWithDir")
	if logger == nil {
		logger = slog.Default()
	}
	return &LlamafileManager{logger: logger, modelsDir: dir}
}

// NewMockModelService creates a new mock model service.
func NewMockModelService() *MockModelService {
	kdeps_debug.Log("enter: NewMockModelService")
	return &MockModelService{
		logger: slog.Default(),
	}
}
