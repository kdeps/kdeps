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

package docker_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/netenv"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildImage_Mock_NilContext(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return nil, errMockNotReached
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "test:latest", nil, false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "reader cannot be nil")
}

func TestBuildImage_Mock_EmptyImageName(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return nil, errMockNotReached
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "", strings.NewReader("FROM alpine"), false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "image name cannot be empty")
}

func TestBuildImage_Mock_Success(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"stream":"built\n"}`)),
			Proto:      "HTTP/1.1",
			ProtoMajor: 1,
			ProtoMinor: 1,
		}, nil
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false)
	require.NoError(t, err)
}

func TestBuildImage_Mock_DaemonError(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return nil, errors.New("connection refused")
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false)
	require.Error(t, err)
	// With no Docker, the error says what to start and how to build with no Docker.
	assert.True(t, strings.HasPrefix(err.Error(), "kdeps cannot reach Docker. Start Docker"), err.Error())
	assert.Contains(t, err.Error(), "kdeps build --to binary")
	assert.NotContains(t, err.Error(), "failed to build image", "the caller says that once")
}

func TestBuildImage_Mock_BuildError(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"error":"manifest not found"}`)),
			Proto:      "HTTP/1.1",
			ProtoMajor: 1,
			ProtoMinor: 1,
		}, nil
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "docker build failed")
}

func TestBuildImage_Mock_ErrorDetail(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"errorDetail":{"message":"build context error"}}`)),
			Proto:      "HTTP/1.1",
			ProtoMajor: 1,
			ProtoMinor: 1,
		}, nil
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "build context error")
}

func TestBuildImage_Mock_NonJSON_Line(t *testing.T) {
	c := newMockDockerClient(t, func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("not json\n{\"stream\":\"ok\\n\"}")),
			Proto:      "HTTP/1.1",
			ProtoMajor: 1,
			ProtoMinor: 1,
		}, nil
	})
	err := c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false)
	require.NoError(t, err)
}

// The daemon does not read the proxy of this computer, so the build gets it.
func TestBuildImage_PassesTheProxy(t *testing.T) {
	for _, name := range append(netenv.ProxyVars(), netenv.NoProxyVars()...) {
		t.Setenv(name, "")
	}
	t.Setenv("HTTPS_PROXY", "http://proxy.example.com:8080")
	var got string
	c := newMockDockerClient(t, func(r *http.Request) (*http.Response, error) {
		got = r.URL.Query().Get("buildargs")
		return nil, errMockNotReached
	})
	require.Error(t, c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false))
	assert.JSONEq(t, `{"HTTPS_PROXY":"http://proxy.example.com:8080",
		"https_proxy":"http://proxy.example.com:8080"}`, got, "curl reads the small letters only")

	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:3128")
	require.Error(t, c.BuildImage(t.Context(), "Dockerfile", "test:latest", strings.NewReader("FROM alpine"), false))
	assert.NotContains(t, got, "3128", "a build cannot reach a proxy on this computer")
}
