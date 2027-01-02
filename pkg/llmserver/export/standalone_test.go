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

package export

import (
	"errors"
	"net"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
)

// standaloneOf generates the router for servers of the engine kind.
func standaloneOf(t *testing.T, kind recipe.EngineKind, servers ...string) *StandaloneRouter {
	t.Helper()
	r := k8sRecipe()
	r.Engine.Kind = kind
	out, err := GenerateStandaloneRouter(StandaloneRouterOptions{Recipe: r, Servers: servers})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// endpointsOf parses the server list that the router reads.
func endpointsOf(t *testing.T, router *StandaloneRouter) []map[string]any {
	t.Helper()
	var file struct {
		Endpoints []map[string]any `yaml:"endpoints"`
	}
	if err := yaml.Unmarshal([]byte(router.Files[StandaloneEndpointsFile]), &file); err != nil {
		t.Fatal(err)
	}
	return file.Endpoints
}

func TestStandaloneRouterListsTheServers(t *testing.T) {
	router := standaloneOf(t, recipe.EngineVLLM, "10.0.0.10:8000", "10.0.0.11:9000", "10.0.0.12")
	got := endpointsOf(t, router)
	if len(got) != 3 {
		t.Fatalf("want 3 servers, got %v", got)
	}
	// The router reads the port as text, and a server without a port has
	// the port of the engine.
	wantPort := []string{"8000", "9000", "8000"}
	for i, e := range got {
		if e["port"] != wantPort[i] {
			t.Errorf("server %d: port %v, want the text %q", i, e["port"], wantPort[i])
		}
	}
	if got[1]["name"] != "server-10-0-0-11-9000" || got[1]["address"] != "10.0.0.11" {
		t.Errorf("second server: %v", got[1])
	}
	labels, _ := got[0]["labels"].(map[string]any)
	if labels[routerEngineLabel] != "vllm" {
		t.Errorf("the router must know the engine of the metrics: %v", got[0])
	}
	if router.Port != DefaultStandaloneRouterPort {
		t.Errorf("port %d", router.Port)
	}
}

// --watch writes the list again with the servers that answer.
func TestStandaloneEndpointsOfSomeServers(t *testing.T) {
	r := k8sRecipe()
	router := standaloneOf(t, recipe.EngineVLLM, "10.0.0.10", "10.0.0.11")
	all, err := StandaloneEndpoints(router.Servers, r)
	if err != nil || all != router.Files[StandaloneEndpointsFile] {
		t.Errorf("the list of all servers must be the first list: %v\n%s", err, all)
	}
	one, err := StandaloneEndpoints(router.Servers[1:], r)
	if err != nil || strings.Contains(one, "10.0.0.10") || !strings.Contains(one, "10.0.0.11") {
		t.Errorf("the list of the second server: %v\n%s", err, one)
	}
	none, err := StandaloneEndpoints(nil, r)
	if err != nil || !strings.Contains(none, "endpoints: []") {
		t.Errorf("the list of no server: %v\n%s", err, none)
	}
}

// A server keeps its name when the list changes: the router then keeps
// what it knows of that server.
func TestStandaloneRouterServerNamesDoNotDependOnTheOrder(t *testing.T) {
	a := standaloneOf(t, recipe.EngineVLLM, "10.0.0.10", "10.0.0.11")
	b := standaloneOf(t, recipe.EngineVLLM, "10.0.0.11")
	if a.Servers[1].Name != b.Servers[0].Name {
		t.Errorf("%s and %s", a.Servers[1].Name, b.Servers[0].Name)
	}
}

func TestStandaloneRouterResolvesNames(t *testing.T) {
	r := k8sRecipe()
	lookup := func(host string) ([]net.IP, error) {
		switch host {
		case "gpu1":
			return []net.IP{net.ParseIP("fd00::1"), net.ParseIP("10.1.2.3")}, nil
		case "six":
			return []net.IP{net.ParseIP("fd00::1")}, nil
		}
		return nil, errors.New("no such host")
	}
	router, err := GenerateStandaloneRouter(StandaloneRouterOptions{
		Recipe: r, Servers: []string{"gpu1:8000"}, Lookup: lookup,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := router.Servers[0].HostPort(); got != "10.1.2.3:8000" {
		t.Errorf("gpu1 is %s", got)
	}
	for server, want := range map[string]string{
		"six":              "no IPv4 address",
		"nobody":           "no address for the name nobody",
		"[fd00::1]:8000":   "IPv4 addresses only",
		"http://10.0.0.1":  "host and the port only",
		"10.0.0.1:8000/v1": "host and the port only",
		"10.0.0.1:port":    "is not a port",
		"10.0.0.1:70000":   "is not a port",
		":8000":            "host is missing",
	} {
		_, err = GenerateStandaloneRouter(StandaloneRouterOptions{
			Recipe: r, Servers: []string{server}, Lookup: lookup,
		})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("--server %s: want %q, got %v", server, want, err)
		}
	}
}

func TestStandaloneRouterRejectsWrongInput(t *testing.T) {
	r := k8sRecipe()
	for name, tc := range map[string]struct {
		opts StandaloneRouterOptions
		want string
	}{
		"no recipe":   {StandaloneRouterOptions{Servers: []string{"10.0.0.1"}}, "recipe is required"},
		"no server":   {StandaloneRouterOptions{Recipe: r}, "add --server"},
		"same server": {StandaloneRouterOptions{Recipe: r, Servers: []string{"10.0.0.1", "10.0.0.1:8000"}}, "the same server"},
		"port":        {StandaloneRouterOptions{Recipe: r, Servers: []string{"10.0.0.1"}, Port: 70000}, "is not a port"},
		"router port": {StandaloneRouterOptions{Recipe: r, Servers: []string{"10.0.0.1"}, Port: 9002}, "use another one"},
	} {
		if _, err := GenerateStandaloneRouter(tc.opts); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: want %q, got %v", name, tc.want, err)
		}
	}
}

// An engine without metrics that the router knows gets no metrics plugins:
// the router would ask each server many times a second for a page it does
// not have.
func TestStandaloneRouterAsksOnlyKnownEnginesForMetrics(t *testing.T) {
	for _, kind := range []recipe.EngineKind{
		recipe.EngineVLLM, recipe.EngineSGLang, recipe.EngineOllama, recipe.EngineTGI,
	} {
		metrics := kind == recipe.EngineVLLM || kind == recipe.EngineSGLang
		router := standaloneOf(t, kind, "10.0.0.1")
		config := router.Files[StandaloneConfigFile]
		if got := strings.Contains(config, "metrics-data-source"); got != metrics {
			t.Errorf("%s: metrics plugins %v, want %v", kind, got, metrics)
		}
		_, labelled := endpointsOf(t, router)[0]["labels"]
		if labelled != metrics {
			t.Errorf("%s: engine label %v, want %v", kind, labelled, metrics)
		}
		var parsed struct {
			Kind      string `yaml:"kind"`
			DataLayer struct {
				Discovery struct {
					Endpoints map[string]string `yaml:"endpoints"`
				} `yaml:"discovery"`
			} `yaml:"dataLayer"`
		}
		if err := yaml.Unmarshal([]byte(config), &parsed); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		discovery := parsed.DataLayer.Discovery.Endpoints["pluginRef"]
		if parsed.Kind != "EndpointPickerConfig" || discovery != "file-discovery" {
			t.Errorf("%s: the router must read the servers from the file: %s", kind, config)
		}
	}
}

// The router does not know llama.cpp: kdeps gives it the names of the queue
// and of the running requests of llama-server --metrics.
func TestStandaloneRouterReadsLlamaCppMetrics(t *testing.T) {
	for _, kind := range []recipe.EngineKind{recipe.EngineLlamaCpp, recipe.EngineLlamaServer, recipe.EngineGGUF} {
		router := standaloneOf(t, kind, "10.0.0.1")
		labels, _ := endpointsOf(t, router)[0]["labels"].(map[string]any)
		if labels[routerEngineLabel] != "llamacpp" {
			t.Errorf("%s: the server must name the llama.cpp metrics: %v", kind, labels)
		}
		var parsed struct {
			Plugins []struct {
				Type       string `yaml:"type"`
				Parameters struct {
					EngineConfigs []map[string]string `yaml:"engineConfigs"`
				} `yaml:"parameters"`
			} `yaml:"plugins"`
		}
		if err := yaml.Unmarshal([]byte(router.Files[StandaloneConfigFile]), &parsed); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		var engines []map[string]string
		for _, p := range parsed.Plugins {
			if p.Type == "core-metrics-extractor" {
				engines = p.Parameters.EngineConfigs
			}
		}
		if len(engines) != 1 || engines[0]["name"] != "llamacpp" ||
			engines[0]["queuedRequestsSpec"] != "llamacpp:requests_deferred" ||
			engines[0]["runningRequestsSpec"] != "llamacpp:requests_processing" {
			t.Errorf("%s: metric names of llama.cpp: %v", kind, engines)
		}
	}
	vllm := standaloneOf(t, recipe.EngineVLLM, "10.0.0.1")
	if strings.Contains(vllm.Files[StandaloneConfigFile], "engineConfigs") {
		t.Error("the router knows vllm: it needs no metric names")
	}
}

// standaloneComposeFile is the part of the Compose file the tests read.
type standaloneComposeFile struct {
	Services map[string]struct {
		Image       string            `yaml:"image"`
		NetworkMode string            `yaml:"network_mode"`
		Volumes     []string          `yaml:"volumes"`
		Command     []string          `yaml:"command"`
		Labels      map[string]string `yaml:"labels"`
	} `yaml:"services"`
}

func composeOf(t *testing.T, router *StandaloneRouter) standaloneComposeFile {
	t.Helper()
	var c standaloneComposeFile
	if err := yaml.Unmarshal([]byte(router.Files[StandaloneComposeFile]), &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestStandaloneRouterCompose(t *testing.T) {
	router := standaloneOf(t, recipe.EngineVLLM, "10.0.0.1")
	c := composeOf(t, router)
	r, p := c.Services["router"], c.Services["proxy"]
	if r.Image != RouterImage+":"+RouterChartVersion || p.Image != RouterProxyImage {
		t.Errorf("images %q and %q", r.Image, p.Image)
	}
	if r.NetworkMode != "host" || p.NetworkMode != "host" {
		t.Error("the proxy calls the router on 127.0.0.1: both need the network of the computer")
	}
	// The folder is mounted, not the file: the router must see a file that
	// was put in place of the old one.
	if len(r.Volumes) != 1 || r.Volumes[0] != "./router:/etc/router:ro" {
		t.Errorf("router volumes %v", r.Volumes)
	}
	flags := strings.Join(r.Command, " ")
	for _, want := range []string{
		"--config-file=/etc/router/config.yaml", "--secure-serving=false", "--health-checking=true",
		"--grpc-port=9002", "--enable-pprof=false",
	} {
		if !strings.Contains(flags, want) {
			t.Errorf("the router needs %s: %s", want, flags)
		}
	}
	if !strings.Contains(router.Files[StandaloneConfigFile], "path: /etc/router/endpoints.yaml") {
		t.Error("the router reads the servers from the mounted folder")
	}
}

func TestStandaloneRouterProxyListensOnThePort(t *testing.T) {
	r := k8sRecipe()
	router, err := GenerateStandaloneRouter(StandaloneRouterOptions{
		Recipe: r, Servers: []string{"10.0.0.1"}, Port: 8500,
	})
	if err != nil {
		t.Fatal(err)
	}
	proxy := router.Files[StandaloneProxyFile]
	var parsed map[string]any
	if err = yaml.Unmarshal([]byte(proxy), &parsed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(proxy, "port_value: 8500") || strings.Contains(proxy, "{{") {
		t.Errorf("the proxy does not listen on 8500:\n%s", proxy)
	}
	if !strings.Contains(proxy, "http_header_name: x-gateway-destination-endpoint") {
		t.Error("the proxy must send the request where the router says")
	}
}

// docker compose up starts a service again only when its definition
// changed. The label changes with the configuration file.
func TestStandaloneRouterMarksAChangedConfiguration(t *testing.T) {
	r := k8sRecipe()
	labels := func(servers []string, port int) (string, string) {
		router, err := GenerateStandaloneRouter(StandaloneRouterOptions{Recipe: r, Servers: servers, Port: port})
		if err != nil {
			t.Fatal(err)
		}
		c := composeOf(t, router)
		return c.Services["router"].Labels["io.kdeps.config"], c.Services["proxy"].Labels["io.kdeps.config"]
	}
	router1, proxy1 := labels([]string{"10.0.0.1"}, 8081)
	router2, proxy2 := labels([]string{"10.0.0.1", "10.0.0.2"}, 8081)
	if router1 == "" || router1 != router2 || proxy1 != proxy2 {
		t.Error("a new server list must not start the router again: it reads the list by itself")
	}
	_, proxy3 := labels([]string{"10.0.0.1"}, 8500)
	if proxy3 == proxy1 {
		t.Error("a new port must start the proxy again")
	}
}
