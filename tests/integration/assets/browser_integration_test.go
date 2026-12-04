// Copyright 2026 Kdeps, KvK 94834768
// Licensed under the Apache License, Version 2.0

package assets_test

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/api"
)

func readAsset(t *testing.T, parts ...string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "..", "assets"}, parts...)...))
	require.NoError(t, err)
	return data
}

// The browser component sends exactly the browser tool's parameters, and the
// tool runs Playwright from a python: block with the playwright package.
func TestBrowser_ComponentMatchesTool(t *testing.T) {
	var tool struct {
		api.DeclaredSpec `yaml:",inline"`

		Parameters map[string]any `yaml:"parameters"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "tools", "browser.yaml"), &tool))
	require.NotNil(t, tool.Python)
	require.NoError(t, tool.Python.Validate())
	assert.Equal(t, []string{"playwright"}, tool.Python.Packages)

	var comp struct {
		Interface struct {
			Inputs []struct {
				Name string `yaml:"name"`
			} `yaml:"inputs"`
		} `yaml:"interface"`
		Resources []struct {
			HTTPClient struct {
				URL  string         `yaml:"url"`
				Data map[string]any `yaml:"data"`
			} `yaml:"httpClient"`
		} `yaml:"resources"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "components", "browser", "component.yaml"), &comp))
	require.Len(t, comp.Resources, 1)
	call := comp.Resources[0].HTTPClient
	assert.Equal(t, "http://kdeps.api/apis/tools.kdeps.io/v1/tools/browser/call", call.URL)

	params := keys(tool.Parameters)
	assert.Equal(t, params, keys(call.Data), "the component sends every tool parameter")
	var inputs []string
	for _, in := range comp.Interface.Inputs {
		inputs = append(inputs, in.Name)
	}
	sort.Strings(inputs)
	assert.Equal(t, params, inputs, "the component has one input per tool parameter")
}

// The computer_use component sends exactly the computer_use tool's
// parameters, and the tool runs Agent S from the gui-agents package.
func TestComputerUse_ComponentMatchesTool(t *testing.T) {
	var tool struct {
		api.DeclaredSpec `yaml:",inline"`

		Parameters map[string]any `yaml:"parameters"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "tools", "computer_use.yaml"), &tool))
	require.NotNil(t, tool.Python)
	require.NoError(t, tool.Python.Validate())
	assert.Equal(t, []string{"gui-agents"}, tool.Python.Packages)
	assert.Contains(t, tool.Python.Script, "AgentS3", "the tool runs Agent S3")

	var comp struct {
		Interface struct {
			Inputs []struct {
				Name     string `yaml:"name"`
				Required bool   `yaml:"required"`
			} `yaml:"inputs"`
		} `yaml:"interface"`
		Resources []struct {
			HTTPClient struct {
				URL  string         `yaml:"url"`
				Data map[string]any `yaml:"data"`
			} `yaml:"httpClient"`
		} `yaml:"resources"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "components", "computer_use", "component.yaml"), &comp))
	require.Len(t, comp.Resources, 1)
	call := comp.Resources[0].HTTPClient
	assert.Equal(t, "http://kdeps.api/apis/tools.kdeps.io/v1/tools/computer_use/call", call.URL)

	params := keys(tool.Parameters)
	assert.Equal(t, params, keys(call.Data), "the component sends every tool parameter")
	var inputs, required []string
	for _, in := range comp.Interface.Inputs {
		inputs = append(inputs, in.Name)
		if in.Required {
			required = append(required, in.Name)
		}
	}
	sort.Strings(inputs)
	assert.Equal(t, params, inputs, "the component has one input per tool parameter")
	assert.Equal(t, []string{"task"}, required)
}

// The browser_session component sends every tool parameter, and the tool
// serves its CDP proxy with websockets and encodes replays with imageio-ffmpeg.
func TestBrowserSession_ComponentMatchesTool(t *testing.T) {
	var tool struct {
		api.DeclaredSpec `yaml:",inline"`

		Parameters map[string]any `yaml:"parameters"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "tools", "browser_session.yaml"), &tool))
	require.NotNil(t, tool.Python)
	require.NoError(t, tool.Python.Validate())
	assert.Equal(t, []string{"playwright", "websockets", "imageio-ffmpeg"}, tool.Python.Packages)

	var comp struct {
		Interface struct {
			Inputs []struct {
				Name string `yaml:"name"`
			} `yaml:"inputs"`
		} `yaml:"interface"`
		Resources []struct {
			HTTPClient struct {
				URL  string         `yaml:"url"`
				Data map[string]any `yaml:"data"`
			} `yaml:"httpClient"`
		} `yaml:"resources"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "components", "browser_session", "component.yaml"), &comp))
	require.Len(t, comp.Resources, 1)
	call := comp.Resources[0].HTTPClient
	assert.Equal(t, "http://kdeps.api/apis/tools.kdeps.io/v1/tools/browser_session/call", call.URL)

	params := keys(tool.Parameters)
	assert.Equal(t, params, keys(call.Data), "the component sends every tool parameter")
	var inputs []string
	for _, in := range comp.Interface.Inputs {
		inputs = append(inputs, in.Name)
	}
	sort.Strings(inputs)
	assert.Equal(t, params, inputs, "the component has one input per tool parameter")
}

// The browser_cdp listener opens through browser_cdp_open and keeps page
// targets only.
func TestBrowserCDP_ListenerUsesTheOpenTool(t *testing.T) {
	var listener struct {
		Requires  map[string]string `yaml:"requires"`
		Websocket struct {
			Open struct {
				Tool string `yaml:"tool"`
			} `yaml:"open"`
			URL string `yaml:"url"`
		} `yaml:"websocket"`
	}
	require.NoError(t, yaml.Unmarshal(readAsset(t, "listeners", "browser_cdp.yaml"), &listener))
	assert.Equal(t, "browser_cdp_open", listener.Websocket.Open.Tool)
	assert.Contains(t, listener.Requires, "tools/browser_cdp_open")
	assert.Equal(t, "{{.open.webSocketDebuggerUrl}}", listener.Websocket.URL)

	var tool api.DeclaredSpec
	require.NoError(t, yaml.Unmarshal(readAsset(t, "tools", "browser_cdp_open.yaml"), &tool))
	require.NotNil(t, tool.HTTP)
	assert.Contains(t, tool.HTTP.URL, "/json/version")
}

func keys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
