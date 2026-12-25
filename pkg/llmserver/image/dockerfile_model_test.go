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

package image

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kdeps/kdeps/v3/pkg/netenv"

	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
)

func ggufRecipe() *recipe.Recipe {
	r := nativeRecipe("sh", "-c", "exec llama-server -m /models/model.gguf")
	r.ID = "llama-server"
	r.Engine.Kind = recipe.EngineLlamaServer
	r.Engine.BaseImage = "llama:cpu"
	r.Engine.GPUImages = map[string]string{"cuda": "llama:cuda", "vulkan": "llama:vulkan"}
	r.Models.Strategy = recipe.ModelCopy
	return r
}

func render(t *testing.T, req BuildRequest) string {
	t.Helper()
	df, err := RenderDockerfile(req)
	if err != nil {
		t.Fatal(err)
	}
	return df
}

func wantRenderError(t *testing.T, req BuildRequest, text string) {
	t.Helper()
	_, err := RenderDockerfile(req)
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Fatalf("want an error with %q, got %v", text, err)
	}
}

func TestDockerfileModelFile(t *testing.T) {
	local := BuildRequest{
		Recipe:    ggufRecipe(),
		Model:     "m",
		Tag:       "t:1",
		ModelFile: &ModelFile{Dir: "/data", Name: "my m.gguf"},
	}
	df := render(t, local)
	if !strings.Contains(df, `COPY --chmod=755 --from=kdeps-model ["my m.gguf", "/models/model.gguf"]`) {
		t.Errorf("the local file is not copied:\n%s", df)
	}
	if !strings.Contains(df, LabelBakedModel+`="true"`) {
		t.Errorf("no label for the model in the image:\n%s", df)
	}
	if args := buildArgs(local); !slices.Contains(args, "kdeps-model=/data") {
		t.Errorf("no build context for the folder of the file: %v", args)
	}

	remote := local
	remote.ModelFile = &ModelFile{URL: "https://example.com/m.gguf", SHA256: "abc"}
	df = render(t, remote)
	if !strings.Contains(
		df,
		`ADD --chmod=755 --checksum=sha256:abc ["https://example.com/m.gguf", "/models/model.gguf"]`,
	) {
		t.Errorf("the file is not downloaded with its checksum:\n%s", df)
	}
	if args := buildArgs(remote); slices.Contains(args, "--build-context") {
		t.Errorf("a URL needs no build context: %v", args)
	}

	wantRenderError(t, BuildRequest{Recipe: ggufRecipe()}, "serves one model file: pass --model")
}

func TestDockerfileGPUImages(t *testing.T) {
	req := BuildRequest{Recipe: ggufRecipe(), ModelFile: &ModelFile{Dir: "/d", Name: "m.gguf"}}
	if df := render(t, req); !strings.Contains(df, "FROM llama:cpu\n") {
		t.Errorf("no --gpu must use the base image:\n%s", df)
	}
	req.GPU = "CUDA"
	if df := render(t, req); !strings.Contains(df, "FROM llama:cuda\n") {
		t.Errorf("--gpu cuda must use its own image:\n%s", df)
	}
	req.GPU = "rocm"
	wantRenderError(t, req, "no image for --gpu rocm (it has: cuda, vulkan)")
}

func TestDockerfileKeyChecks(t *testing.T) {
	r := nativeRecipe("engine")
	if df := render(
		t,
		BuildRequest{Recipe: r, RequireAuth: true},
	); !strings.Contains(
		df,
		"ENV LLM_AUTH_REQUIRED=true",
	) {
		t.Errorf("--require-auth is not in the image:\n%s", df)
	}
	wantRenderError(t, BuildRequest{Recipe: r, APIKeyEnv: "MY-KEY; rm"}, "is not a variable name")
	r.Engine.APIKey = ""
	wantRenderError(t, BuildRequest{Recipe: r, RequireAuth: true}, "does not check an API key")
}

func TestDockerfilePullAtBuild(t *testing.T) {
	r := nativeRecipe("engine")
	r.Models.PullScript = `download "$LLM_MODEL"`
	r.Models.TokenEnv = "HF_TOKEN"
	req := BuildRequest{Recipe: r, Model: "org/m", Tag: "t:1", PullAtBuild: true}
	files, err := RenderFiles(req)
	if err != nil {
		t.Fatal(err)
	}
	if got := files["pull-model.sh"]; got != "#!/bin/sh\nset -e\ndownload \"$LLM_MODEL\"\n" {
		t.Errorf("pull script: %q", got)
	}
	if !strings.Contains(files["Dockerfile"], "--mount=type=secret,id=HF_TOKEN") {
		t.Errorf("the token is not a build secret:\n%s", files["Dockerfile"])
	}

	t.Setenv("HF_TOKEN", "secret-value")
	args := buildArgs(req)
	if !slices.Contains(args, "id=HF_TOKEN,env=HF_TOKEN") || strings.Contains(strings.Join(args, " "), "secret-value") {
		t.Errorf("the token must be passed by name: %v", args)
	}
	os.Unsetenv("HF_TOKEN")
	if slices.Contains(buildArgs(req), "--secret") {
		t.Error("--secret without a token")
	}

	wantRenderError(t, BuildRequest{Recipe: r, PullAtBuild: true}, "--pull-at-build needs --model")
	r.Models.PullScript = ""
	wantRenderError(t, req, "it has no models.pull_script")

	files, err = RenderFiles(BuildRequest{Recipe: sampleRecipe(), Model: "m", PullAtBuild: true})
	if err != nil || !strings.Contains(files["pull-model.sh"], `ollama pull "$LLM_MODEL"`) {
		t.Errorf("an old ollama recipe still pulls: %v %q", err, files["pull-model.sh"])
	}
}

func TestBuild_CompanyNetwork(t *testing.T) {
	for _, name := range append(netenv.ProxyVars(), netenv.NoProxyVars()...) {
		t.Setenv(name, "")
	}
	t.Setenv(netenv.CAFileEnv, "")
	req := BuildRequest{Recipe: sampleRecipe(), Model: "m", Tag: "t:1"}
	if args := buildArgs(req); slices.Contains(args, "--build-arg") {
		t.Errorf("a build argument without a proxy: %v", args)
	}
	t.Setenv("HTTPS_PROXY", "http://joe:secret@proxy.example.com:8080")
	args := strings.Join(buildArgs(req), " ")
	if !strings.Contains(args, "--build-arg HTTPS_PROXY ") || strings.Contains(args, "secret") {
		t.Errorf("the proxy must be passed by name: %s", args)
	}

	server := httptest.NewTLSServer(http.NotFoundHandler())
	defer server.Close()
	file := filepath.Join(t.TempDir(), "ca.cer")
	if err := os.WriteFile(file, server.Certificate().Raw, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(netenv.CAFileEnv, file)
	files, err := RenderFiles(req)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(files[netenv.ImageCAFile], "BEGIN CERTIFICATE") ||
		!strings.Contains(files["Dockerfile"], "COPY company-ca.crt ") {
		t.Errorf("the certificate is not in the image:\n%s", files["Dockerfile"])
	}
}
