// Copyright 2026 Kdeps, KvK 94834768
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package iso

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kdeps/kdeps/v3/pkg/domain"
)

func TestGenerateConfigYAML_Service(t *testing.T) {
	b := &Builder{
		Hostname: "test-host",
		Format:   "iso-efi",
		Arch:     "amd64",
	}

	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{
			Name:    "fat-test",
			Version: "1.0.0",
		},
	}

	yaml, err := b.GenerateConfigYAML("my-image:latest", workflow)
	if err != nil {
		t.Fatalf("GenerateConfigYAML failed: %v", err)
	}

	if len(yaml) == 0 {
		t.Error("expected non-empty YAML output")
	}
}

func TestGenerateConfigYAML_NilWorkflow(t *testing.T) {
	b := &Builder{Hostname: "test-host"}

	_, err := b.GenerateConfigYAML("my-image:latest", nil)
	if err == nil {
		t.Error("expected error for nil workflow, got nil")
	}
}

func TestGenerateConfigYAML_EmptyHostname(t *testing.T) {
	b := &Builder{} // empty hostname → should default

	workflow := &domain.Workflow{}

	_, err := b.GenerateConfigYAML("my-image:latest", workflow)
	if err != nil {
		t.Fatalf("expected no error with empty hostname, got: %v", err)
	}
}

func TestGenerateConfigYAML_MarshalError(t *testing.T) {
	orig := yamlMarshal
	t.Cleanup(func() { yamlMarshal = orig })
	yamlMarshal = func(_ interface{}) ([]byte, error) {
		return nil, errors.New("marshal failed")
	}

	builder := &Builder{Hostname: "test-host"}
	workflow := &domain.Workflow{
		Metadata: domain.WorkflowMetadata{Name: "yaml-test"},
	}

	_, err := builder.GenerateConfigYAML("yaml-test:1.0.0", workflow)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to marshal LinuxKit config")
}
