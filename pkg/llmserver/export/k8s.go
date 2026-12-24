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
	"fmt"
	"strings"

	"github.com/kdeps/kdeps/v3/pkg/llmserver/image"
	"github.com/kdeps/kdeps/v3/pkg/llmserver/recipe"
)

// K8sOptions configures appliance Kubernetes manifests.
type K8sOptions struct {
	Recipe   *recipe.Recipe
	Image    string
	Name     string
	Replicas int
	// Model is recorded as an env for pull-at-start engines.
	Model string
	// APIKeySecretName if set, mounts LLM_API_KEY from that secret key "api-key".
	APIKeySecretName string
	// TokenSecretName if set, gives the engine's token for gated models
	// (HF_TOKEN) from that secret key "token".
	TokenSecretName string
	// GPU is the --gpu profile; the pod then asks for one GPU.
	GPU string
	// Storage is the size of a volume for downloaded models, e.g. "50Gi".
	Storage string
}

// gpuResource is the resource name of the Kubernetes device plugin for a GPU.
func gpuResource(gpu string) string {
	switch gpu {
	case "cuda":
		return "nvidia.com/gpu"
	case "rocm":
		return "amd.com/gpu"
	case "intel":
		return "gpu.intel.com/i915"
	}
	return ""
}

// check finds the options that the recipe or Kubernetes cannot honor.
func (opts K8sOptions) check() error {
	if opts.Recipe == nil {
		return errors.New("recipe is required")
	}
	if strings.TrimSpace(opts.Image) == "" {
		return errors.New("image is required")
	}
	r := opts.Recipe
	if err := recipe.Validate(r); err != nil {
		return err
	}
	if opts.APIKeySecretName != "" && r.Engine.APIKey == "" {
		return image.NoKeyCheckError(r)
	}
	if opts.TokenSecretName != "" && r.Models.TokenEnv == "" {
		return fmt.Errorf("recipe %q has no models.token_env: its engine uses no token", r.ID)
	}
	if opts.GPU != "" && gpuResource(opts.GPU) == "" {
		return fmt.Errorf("no Kubernetes device plugin is known for --gpu %s: use cuda, rocm or intel", opts.GPU)
	}
	if opts.Storage != "" {
		if r.Models.CacheDir == "" {
			return fmt.Errorf("recipe %q has no models.cache_dir: there is no folder to keep", r.ID)
		}
		if opts.Replicas > 1 {
			return errors.New("--storage makes a volume for one pod: use --replicas 1, " +
				"or build the image with --pull-at-build and leave --storage out")
		}
	}
	return nil
}

// GenerateK8sManifests returns Deployment + Service YAML for an LLM appliance.
// This is not the workflow Generator — no API server / web server ports.
//
//nolint:funlen // manifest template is intentionally linear
func GenerateK8sManifests(opts K8sOptions) (string, error) {
	opts.GPU = strings.ToLower(strings.TrimSpace(opts.GPU))
	if err := opts.check(); err != nil {
		return "", err
	}
	r := opts.Recipe
	name := opts.Name
	if name == "" {
		name = "kdeps-llm-" + r.ID
	}
	name = sanitizeName(name)
	replicas := opts.Replicas
	if replicas <= 0 {
		replicas = 1
	}
	port := r.API.Port
	model := opts.Model
	if model == "" {
		model = r.Models.Default
	}

	var b strings.Builder
	if opts.Storage != "" {
		writePVC(&b, name, opts.Storage)
	}
	// Deployment
	fmt.Fprintf(&b, "apiVersion: apps/v1\n")
	fmt.Fprintf(&b, "kind: Deployment\n")
	fmt.Fprintf(&b, "metadata:\n")
	fmt.Fprintf(&b, "  name: %s\n", name)
	fmt.Fprintf(&b, "  labels:\n")
	fmt.Fprintf(&b, "    app.kubernetes.io/name: %s\n", name)
	fmt.Fprintf(&b, "    app.kubernetes.io/component: llm-server\n")
	fmt.Fprintf(&b, "    org.kdeps.llm-engine: %s\n", r.ID)
	fmt.Fprintf(&b, "spec:\n")
	fmt.Fprintf(&b, "  replicas: %d\n", replicas)
	if opts.Storage != "" {
		// The new pod can mount the volume only after the old one is gone.
		b.WriteString("  strategy:\n    type: Recreate\n")
	}
	fmt.Fprintf(&b, "  selector:\n")
	fmt.Fprintf(&b, "    matchLabels:\n")
	fmt.Fprintf(&b, "      app.kubernetes.io/name: %s\n", name)
	fmt.Fprintf(&b, "  template:\n")
	fmt.Fprintf(&b, "    metadata:\n")
	fmt.Fprintf(&b, "      labels:\n")
	fmt.Fprintf(&b, "        app.kubernetes.io/name: %s\n", name)
	fmt.Fprintf(&b, "        app.kubernetes.io/component: llm-server\n")
	fmt.Fprintf(&b, "    spec:\n")
	fmt.Fprintf(&b, "      containers:\n")
	fmt.Fprintf(&b, "        - name: llm\n")
	fmt.Fprintf(&b, "          image: %s\n", opts.Image)
	fmt.Fprintf(&b, "          ports:\n")
	fmt.Fprintf(&b, "            - name: openai\n")
	fmt.Fprintf(&b, "              containerPort: %d\n", port)
	writeK8sEnv(&b, opts, model)
	// The first start can download the model: Kubernetes waits for it up to an
	// hour before the two other probes begin.
	writeProbe(&b, "startupProbe", r.API.Health.Path, startupFailures)
	writeProbe(&b, "readinessProbe", r.API.Health.Path, probeFailures)
	writeProbe(&b, "livenessProbe", r.API.Health.Path, probeFailures)
	writeK8sResources(&b, r.Resources.MemoryHint, gpuResource(opts.GPU))
	if opts.Storage != "" {
		fmt.Fprintf(
			&b,
			"          volumeMounts:\n            - name: models\n              mountPath: %s\n",
			r.Models.CacheDir,
		)
		fmt.Fprintf(
			&b,
			"      volumes:\n        - name: models\n          persistentVolumeClaim:\n            claimName: %s-models\n",
			name,
		)
	}
	b.WriteString("---\n")
	// Service
	fmt.Fprintf(&b, "apiVersion: v1\n")
	fmt.Fprintf(&b, "kind: Service\n")
	fmt.Fprintf(&b, "metadata:\n")
	fmt.Fprintf(&b, "  name: %s\n", name)
	fmt.Fprintf(&b, "  labels:\n")
	fmt.Fprintf(&b, "    app.kubernetes.io/name: %s\n", name)
	fmt.Fprintf(&b, "    app.kubernetes.io/component: llm-server\n")
	fmt.Fprintf(&b, "spec:\n")
	fmt.Fprintf(&b, "  selector:\n")
	fmt.Fprintf(&b, "    app.kubernetes.io/name: %s\n", name)
	fmt.Fprintf(&b, "  ports:\n")
	fmt.Fprintf(&b, "    - name: openai\n")
	fmt.Fprintf(&b, "      port: %d\n", port)
	fmt.Fprintf(&b, "      targetPort: openai\n")
	fmt.Fprintf(&b, "  type: ClusterIP\n")
	return b.String(), nil
}

func writePVC(b *strings.Builder, name, size string) {
	b.WriteString("apiVersion: v1\nkind: PersistentVolumeClaim\nmetadata:\n")
	fmt.Fprintf(b, "  name: %s-models\n  labels:\n    app.kubernetes.io/name: %s\n", name, name)
	b.WriteString("spec:\n  accessModes: [ReadWriteOnce]\n  resources:\n    requests:\n")
	fmt.Fprintf(b, "      storage: %q\n---\n", size)
}

func writeK8sEnv(b *strings.Builder, opts K8sOptions, model string) {
	secret := func(env, name, key string) {
		fmt.Fprintf(b, "            - name: %s\n              valueFrom:\n                secretKeyRef:\n", env)
		fmt.Fprintf(b, "                  name: %s\n                  key: %s\n", name, key)
	}
	// An engine with a model file serves the file in the image; the name does
	// not change it.
	if opts.Recipe.ModelFileFormat() != "" {
		model = ""
	}
	if model == "" && opts.APIKeySecretName == "" && opts.TokenSecretName == "" {
		return
	}
	b.WriteString("          env:\n")
	if model != "" {
		fmt.Fprintf(b, "            - name: LLM_MODEL\n              value: %q\n", model)
	}
	if opts.APIKeySecretName != "" {
		b.WriteString("            - name: LLM_AUTH_REQUIRED\n              value: \"true\"\n")
		secret("LLM_API_KEY", opts.APIKeySecretName, "api-key")
	}
	if opts.TokenSecretName != "" {
		secret(opts.Recipe.Models.TokenEnv, opts.TokenSecretName, "token")
	}
}

// The probes run every 10 seconds: three failures count after start, and the
// start itself can take an hour.
const (
	probePeriod     = 10
	probeFailures   = 3
	startupFailures = 360
)

func writeProbe(b *strings.Builder, probe, path string, failures int) {
	fmt.Fprintf(
		b,
		"          %s:\n            httpGet:\n              path: %s\n              port: openai\n",
		probe,
		path,
	)
	fmt.Fprintf(
		b,
		"            timeoutSeconds: 5\n            periodSeconds: %d\n            failureThreshold: %d\n",
		probePeriod,
		failures,
	)
}

func writeK8sResources(b *strings.Builder, memory, gpu string) {
	if memory == "" && gpu == "" {
		return
	}
	b.WriteString("          resources:\n")
	if memory != "" {
		fmt.Fprintf(b, "            requests:\n              memory: %q\n", memory)
	}
	if gpu != "" {
		fmt.Fprintf(b, "            limits:\n              %s: 1\n", gpu)
	}
}

const k8sNameMaxLen = 63

func sanitizeName(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "kdeps-llm"
	}
	if len(out) > k8sNameMaxLen {
		out = out[:k8sNameMaxLen]
	}
	return out
}
