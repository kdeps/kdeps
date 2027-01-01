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

// Package telemetry exports kdeps runs as OpenTelemetry traces. It is off
// unless the standard OTLP endpoint variable is set
// (OTEL_EXPORTER_OTLP_ENDPOINT or OTEL_EXPORTER_OTLP_TRACES_ENDPOINT). The
// exporter reads the other OTEL_* variables (headers, protocol settings).
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/kdeps/kdeps/v3/pkg/events"
	kdepslog "github.com/kdeps/kdeps/v3/pkg/log"

	"github.com/kdeps/kdeps/v3/pkg/nethosts"
)

const tracerName = "github.com/kdeps/kdeps"

var enabled bool //nolint:gochecknoglobals // the process has one trace export, set once at start

// Enabled reports whether Setup turned the export on.
func Enabled() bool { return enabled }

// Endpoint is the address that the traces go to, or "" when the export is off.
func Endpoint() string {
	if !enabled {
		return ""
	}
	_, target := endpoint()
	return target
}

// endpoint is the variable that sets the address of the traces, and its value.
func endpoint() (string, string) {
	for _, name := range []string{"OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "OTEL_EXPORTER_OTLP_ENDPOINT"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return name, value
		}
	}
	return "", ""
}

// checkEndpoint refuses an address that the exporter reads in another way than
// the person means: it takes one with no http:// as HTTPS, or as no host.
func checkEndpoint(name, target string) error {
	u, err := url.Parse(target)
	if err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		return nil
	}
	return fmt.Errorf("%s is %q: start it with http:// or https://, for example http://127.0.0.1:4318", name, target)
}

// Setup starts the trace export when an OTLP endpoint is set. The returned
// func flushes and stops it; call it before the process exits.
func Setup(ctx context.Context) (func(context.Context) error, error) {
	name, target := endpoint()
	if target == "" {
		return func(context.Context) error { return nil }, nil
	}
	if err := checkEndpoint(name, target); err != nil {
		return nil, err
	}
	if err := nethosts.CheckDSN(target); err != nil {
		return nil, err
	}
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		kdepslog.Warn("traces not sent", "endpoint", target, "error", err.Error())
	}))
	exp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, err
	}
	service := os.Getenv("OTEL_SERVICE_NAME")
	if service == "" {
		service = "kdeps"
	}
	res, err := sdkresource.Merge(sdkresource.Default(),
		sdkresource.NewSchemaless(attribute.String("service.name", service)))
	if err != nil {
		res = sdkresource.Default()
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(res))
	Use(tp)
	return tp.Shutdown, nil
}

// Use sends the run traces to tp. Setup calls it; a test or a program that
// embeds kdeps can call it with its own provider.
func Use(tp trace.TracerProvider) {
	otel.SetTracerProvider(tp)
	enabled = true
}

// Run is the trace of one workflow run: a root span, and a child span per
// step. It is the run emitter of the run, so it gets the step events.
type Run struct {
	root  trace.Span
	ctx   context.Context
	mu    sync.Mutex
	steps map[string]trace.Span
}

// StartRun starts the root span of a run of workflow. A span in ctx becomes
// its parent.
func StartRun(ctx context.Context, workflow, runID string) (context.Context, *Run) {
	ctx, root := otel.Tracer(tracerName).Start(ctx, "workflow "+workflow, //nolint:spancheck // Run.End ends it
		trace.WithAttributes(attribute.String("kdeps.workflow", workflow), attribute.String("kdeps.run.id", runID)))
	return ctx, &Run{root: root, ctx: ctx, steps: map[string]trace.Span{}} //nolint:spancheck // Run.End ends it
}

// Emit turns step events into step spans.
func (r *Run) Emit(ev events.Event) {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch ev.Event {
	case events.EventResourceStarted:
		_, span := otel.Tracer(tracerName).Start(r.ctx, "step "+ev.ActionID,
			trace.WithTimestamp(ev.EmittedAt),
			trace.WithAttributes(
				attribute.String("kdeps.step", ev.ActionID),
				attribute.String("kdeps.step.type", ev.ResourceType),
			))
		r.steps[ev.ActionID] = span
	case events.EventApprovalWaiting:
		r.root.AddEvent("approval waiting", trace.WithTimestamp(ev.EmittedAt),
			trace.WithAttributes(attribute.String("kdeps.step", ev.ActionID)))
	case events.EventResourceCompleted, events.EventResourceFailed, events.EventResourceSkipped:
		r.endStep(ev)
	case events.EventWorkflowStarted, events.EventWorkflowCompleted, events.EventWorkflowFailed,
		events.EventResourceRetrying, events.EventResourceProgress:
		// The root span starts in StartRun and ends in End.
	}
}

// endStep ends the span of a step that completed, failed or was skipped.
func (r *Run) endStep(ev events.Event) {
	span := r.steps[ev.ActionID]
	if span == nil {
		return
	}
	delete(r.steps, ev.ActionID)
	if ev.Usage != nil {
		// The names of the OpenTelemetry conventions for generative AI.
		span.SetAttributes(
			attribute.String("gen_ai.request.model", ev.Usage.Model),
			attribute.Int64("gen_ai.usage.input_tokens", ev.Usage.InputTokens),
			attribute.Int64("gen_ai.usage.output_tokens", ev.Usage.OutputTokens),
		)
		if ev.Usage.CostUSD > 0 {
			span.SetAttributes(attribute.Float64("kdeps.usage.cost_usd", ev.Usage.CostUSD))
		}
	}
	if ev.Event == events.EventResourceFailed {
		span.SetAttributes(attribute.String("kdeps.failure.class", string(ev.FailureClass)))
		span.SetStatus(codes.Error, ev.Detail)
	}
	if ev.Event == events.EventResourceSkipped {
		span.SetAttributes(attribute.Bool("kdeps.step.skipped", true))
	}
	span.End(trace.WithTimestamp(ev.EmittedAt))
}

// Close is a no-op: End ends the run.
func (r *Run) Close() {}

// End ends the root span, and any step span still open, with the run error.
// A run that waits for an approval ends its span with no error.
func (r *Run) End(err error, waiting bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	for id, span := range r.steps {
		span.End(trace.WithTimestamp(now))
		delete(r.steps, id)
	}
	switch {
	case waiting:
		r.root.SetAttributes(attribute.Bool("kdeps.run.waiting", true))
	case err != nil && !errors.Is(err, context.Canceled):
		r.root.SetStatus(codes.Error, err.Error())
	case err != nil:
		r.root.SetAttributes(attribute.Bool("kdeps.run.cancelled", true))
	}
	r.root.End(trace.WithTimestamp(now))
}
