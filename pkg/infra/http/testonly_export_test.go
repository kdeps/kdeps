package http

import (
	"log/slog"

	kdeps_debug "github.com/kdeps/kdeps/v3/pkg/debug"
	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/parser/yaml"
)

// GetLoggerForTesting returns the logger for testing.
func (s *Server) GetLoggerForTesting() *slog.Logger {
	kdeps_debug.Log("enter: GetLoggerForTesting")
	return s.logger
}

// GetWorkflowForTesting returns the workflow for testing.
func (s *Server) GetWorkflowForTesting() *domain.Workflow {
	kdeps_debug.Log("enter: GetWorkflowForTesting")
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Workflow
}

// GetUploadHandlerForTesting returns the upload handler for testing.
func (s *Server) GetUploadHandlerForTesting() *UploadHandler {
	kdeps_debug.Log("enter: GetUploadHandlerForTesting")
	return s.uploadHandler
}

// GetFileStoreForTesting returns the file store for testing.
func (s *Server) GetFileStoreForTesting() domain.FileStore {
	kdeps_debug.Log("enter: GetFileStoreForTesting")
	return s.fileStore
}

// GetParserForTesting returns the parser for testing.
func (s *Server) GetParserForTesting() *yaml.Parser {
	kdeps_debug.Log("enter: GetParserForTesting")
	return s.parser
}

// GetWorkflowPathForTesting returns the workflow path for testing.
func (s *Server) GetWorkflowPathForTesting() string {
	kdeps_debug.Log("enter: GetWorkflowPathForTesting")
	return s.workflowPath
}

// ConfigureRouterForTest adds the middleware and the routes, as Start does.
func (s *Server) ConfigureRouterForTest() error { return s.configureRouter(false) }
