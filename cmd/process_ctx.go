package cmd

import (
	"context"

	"github.com/kdeps/kdeps/v3/pkg/domain"
	"github.com/kdeps/kdeps/v3/pkg/phonehome"
)

// processRootCtx is the process's one root context; context.Background is
// only created here. Every command's work derives from it, directly or through
// the cobra command's context.
//
//nolint:gochecknoglobals // the single process root and the runs under it
var (
	processRootCtx = phonehome.NewContext(context.Background())
	serverRuns     = newRunGroup(processRootCtx)
)

// processRoot returns the process root context.
func processRoot() context.Context { return processRootCtx }

// processParent returns parent, or the process root when the command has none.
func processParent(parent context.Context) context.Context {
	if parent == nil {
		return processRoot()
	}
	return parent
}

// runGroup is the context of a group of runs and what ends it.
type runGroup struct {
	root func() context.Context
	end  context.CancelCauseFunc
}

func newRunGroup(parent context.Context) *runGroup {
	ctx, end := context.WithCancelCause(parent)
	return &runGroup{root: func() context.Context { return ctx }, end: end}
}

// serverRunsRoot returns the context that the runs of this process derive from.
func serverRunsRoot() context.Context { return serverRuns.root() }

// stopServerRuns ends the runs in progress, with the commands that they
// started. The process stops after it: a later run ends at once too.
func stopServerRuns() { serverRuns.end(domain.ErrServerStopping) }
