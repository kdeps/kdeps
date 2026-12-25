// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package telemetry

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/kdeps/kdeps/v3/pkg/events"
)

func TestSetup_OffWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")
	stop, err := Setup(t.Context())
	require.NoError(t, err)
	require.NoError(t, stop(t.Context()))
}

func TestRun_StepSpansUnderTheRunSpan(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	Use(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	assert.True(t, Enabled())

	_, run := StartRun(t.Context(), "deploy", "run-1")
	run.Emit(events.ResourceStarted("deploy", "build", "exec"))
	built := events.ResourceCompleted("deploy", "build", "exec")
	built.Usage = &events.Usage{Model: "m1", Calls: 1, InputTokens: 100, OutputTokens: 20}
	run.Emit(built)
	run.Emit(events.ResourceStarted("deploy", "push", "exec"))
	run.Emit(events.ResourceFailed("deploy", "push", "exec", errors.New("refused")))
	run.Emit(events.ResourceStarted("deploy", "left", "exec")) // still open at the end
	run.End(errors.New("push failed"), false)

	spans := map[string]sdktrace.ReadOnlySpan{}
	for _, s := range rec.Ended() {
		spans[s.Name()] = s
	}
	require.Len(t, spans, 4)
	root := spans["workflow deploy"]
	assert.Equal(t, codes.Error, root.Status().Code)
	for _, name := range []string{"step build", "step push", "step left"} {
		assert.Equal(t, root.SpanContext().SpanID(), spans[name].Parent().SpanID(), name)
	}
	assert.Subset(t, spans["step build"].Attributes(), []attribute.KeyValue{
		attribute.String("gen_ai.request.model", "m1"),
		attribute.Int64("gen_ai.usage.input_tokens", 100),
		attribute.Int64("gen_ai.usage.output_tokens", 20),
	})
	assert.Equal(t, codes.Error, spans["step push"].Status().Code)
	assert.Equal(t, "refused", spans["step push"].Status().Description)

	_, waiting := StartRun(t.Context(), "deploy", "run-2")
	waiting.End(errors.New("suspended"), true)
	last := rec.Ended()[len(rec.Ended())-1]
	assert.Equal(t, codes.Unset, last.Status().Code, "a run that waits is not an error")
}
