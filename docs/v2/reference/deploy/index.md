# kdeps deploy reference

This page lists every field and option. The [overview](/deploy/) shows what it does and a first example.


kdeps deploy ships the workflow that you tested locally, with no change. It
packages the workflow and builds an image with no Dockerfile. It runs the
image as a Docker container, a Kubernetes deployment, a bootable ISO, or one
self-contained binary. All of these use the same `workflow.yaml`.

```bash
kdeps bundle build .      # workflow + model -> Docker image
```

**Not this?** To deploy a shared model server instead of an agent, that is
[kdeps LLM server](/llm-server/). To publish an agent for others to install
and not run it yourself, [kdeps registry](/registry/).

---

End-to-end CI/CD pipeline: package your workflow, build a Docker image, push to a registry, and deploy to Kubernetes.

## Overview

```d2
direction: right

A: "1. Validate\nkdeps validate\nworkflow.yaml"
B: "2. Package\nkdeps bundle\npackage"
C: "3. Build\nkdeps bundle\nbuild + docker push"
D: "4. Deploy\nkubectl\napply"

A -> B -> C -> D
```

Each step is a single `kdeps` command. No Dockerfiles, no manual YAML authoring, no glue scripts.

## Step 1: validate

Validate the schema and dependencies before you package the workflow:

```bash
kdeps validate workflow.yaml
```

This catches YAML syntax errors, missing dependencies, circular references, and bad expressions before they reach production. Always run this in CI before you package.

## Step 2: package

Create a portable `.kdeps` archive containing the workflow and all resources:

```bash
kdeps bundle package . --output dist/
# Creates: dist/my-agent-1.0.0.kdeps
```

The archive includes `workflow.yaml`, all resource files, Python requirements, data files, and assets. Respects `.kdepsignore` exclusions. Hidden files (`.env`, `.git`), earlier packages (`.kdeps`, `.kagency`, `.komponent`) and binaries from `kdeps bundle prepackage` (`NAME-VERSION-os-arch`) stay out, so packaging again in the same folder does not carry them. The [databases of the project](/workflow/databases#keep-the-data-when-you-deploy) stay out too: they have the data of your computer.

## Step 3: build Docker image

Build a Docker image from the package:

```bash
kdeps bundle build dist/my-agent-1.0.0.kdeps \
  --tag registry.example.com/my-agent:v1.0.0
docker push registry.example.com/my-agent:v1.0.0
```

No Dockerfile needed - kdeps generates a multi-stage build from your workflow config. GPU support is a flag away:

```bash
kdeps bundle build dist/my-agent-1.0.0.kdeps \
  --tag registry.example.com/my-agent:v1.0.0-gpu \
  --gpu cuda
docker push registry.example.com/my-agent:v1.0.0-gpu
```

See [Docker deployment](/deploy/docker) for base OS selection, offline mode, and custom image configuration.

## Step 4: deploy to Kubernetes

Generate Kubernetes manifests and apply them:

```bash
kdeps export k8s dist/my-agent-1.0.0.kdeps \
  --image registry.example.com/my-agent:v1.0.0 \
  --output k8s.yaml

kubectl apply -f k8s.yaml
kubectl rollout status deployment/my-agent
```

By default the manifest is a Knative Service that scales to zero. `deploy.scale` selects KEDA or a fixed Deployment instead.

See [Kubernetes deployment](/deploy/kubernetes) for the manifest structure, health checks and scale settings.

## CI/CD pipeline example

These examples deploy a tag. For the check of each pull request, `kdeps export ci` writes the file: see [Work on an agent in a team](/workflow/teams).

### GitHub Actions

```yaml
# .github/workflows/deploy.yml
name: Deploy
on:
  push:
    tags: ['v*']

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Install kdeps
        run: curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh

      - name: Validate
        run: kdeps validate --skip-env --format github

      - name: Package
        run: kdeps bundle package . --output dist/

      - name: Build and Push
        run: |
          kdeps bundle build dist/*.kdeps \
            --tag ${{ secrets.REGISTRY }}/my-agent:${{ github.ref_name }}
          docker push ${{ secrets.REGISTRY }}/my-agent:${{ github.ref_name }}
        env:
          DOCKER_CONFIG: ${{ secrets.DOCKER_CONFIG }}

      - name: Deploy to K8s
        run: |
          kdeps export k8s dist/*.kdeps \
            --image ${{ secrets.REGISTRY }}/my-agent:${{ github.ref_name }} \
            --output k8s.yaml
          kubectl apply -f k8s.yaml
```

### GitLab CI

```yaml
# .gitlab-ci.yml
deploy:
  stage: deploy
  only:
    - tags
  script:
    - curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
    - kdeps validate --skip-env workflow.yaml
    - kdeps bundle package . --output dist/
    - kdeps bundle build dist/*.kdeps --tag $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG
    - docker push $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG
    - kdeps export k8s dist/*.kdeps --image $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG --output k8s.yaml
    - kubectl apply -f k8s.yaml
```

## Standalone binaries (no Docker)

For edge deployments that cannot run containers, use the prepackage flow:

```bash
kdeps bundle package . --output dist/
```

You can deploy the `.kdeps` archive directly on a machine that has kdeps:

```bash
export KDEPS_API_AUTH_TOKEN=api-secret
kdeps run dist/my-agent-1.0.0.kdeps --port 16395
```

See [Standalone binaries](/deploy/binaries) for self-contained single-binary exports.

## Optional: LLM server appliance (not an agent)

To deploy a shared OpenAI-compatible inference server (no workflow) for many kdeps clients:

```bash
kdeps llm list
kdeps llm build --engine ollama --model llama3.2 --tag registry.example.com/llm:v1
docker push registry.example.com/llm:v1
kdeps llm export k8s --engine ollama --image registry.example.com/llm:v1 -o llm.yaml
kubectl apply -f llm.yaml
kdeps llm client-config --url http://kdeps-llm-ollama:8000/v1
```

Stock engines include `ollama`, `llamafile`, `gguf` / `llama-server`, `llamacpp`, `vllm`, `tgi`, `sglang`, and `localai`. GPU engines require `--gpu cuda` (or another profile).

See [LLM server appliance](/llm-server/) and [LLM commands](/reference/llm-server/cli).

## HTTPS on a custom domain

After deploy, enable HTTPS either at the load balancer/Ingress or in-process:

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # cert hostname; its A/AAAA record must point here
    email: ops@example.com           # Let's Encrypt registration email
  apiServer:
    hostIp: "0.0.0.0"                # listen on every interface
    portNum: 443                     # HTTPS + TLS-ALPN-01; also open port 80 for HTTP-01
```

Open ports 80 and 443, point DNS at the service, and persist `cacheDir` (default `~/.kdeps/letsencrypt`). Details: [TLS and HTTPS](/deploy/tls-https).

## See also

- [Docker deployment](/deploy/docker) - image build details, base OS, GPU support
- [Kubernetes deployment](/deploy/kubernetes) - manifest structure, health checks
- [Standalone binaries](/deploy/binaries) - single-binary edge exports
- [LLM server appliance](/llm-server/) - shared inference server
- [CLI packaging commands](/reference/deploy/cli) - all bundle and export commands
