# kdeps deploy reference

This page lists every field and option. The [overview](/deploy/) shows what it does and a first example.


This page is a full pipeline for CI: package the workflow, build a Docker image, push it to a registry, and deploy it to Kubernetes. The [deploy overview](/deploy/) helps you select a way to ship.

## Overview

```d2
direction: right

A: "1. Validate\nkdeps validate\nworkflow.yaml"
B: "2. Package\nkdeps build\n--to package"
C: "3. Build\nkdeps build\n+ docker push"
D: "4. Deploy\nkubectl\napply"

A -> B -> C -> D
```

Each step is a single `kdeps` command. No Dockerfiles, no manual YAML authoring, no glue scripts.

## Step 1: validate

Validate the schema and dependencies before you package the workflow:

```bash
kdeps validate workflow.yaml
```

This catches YAML syntax errors, missing dependencies, circular references, and bad expressions before they reach production. It also fails when an API key or a connection of the workflow is not set (`missing runtime configuration`). In CI, where the keys are not set, run `kdeps validate --skip-env`: it checks only the files.

## Step 2: package

Create a portable `.kdeps` archive containing the workflow and all resources:

```bash
kdeps build --to package . --output dist/
# Creates: dist/my-agent-1.0.0.kdeps
```

The archive includes `workflow.yaml`, all resource files, Python requirements, data files, and assets. Respects `.kdepsignore` exclusions. Hidden files (`.env`, `.git`), earlier packages (`.kdeps`, `.kagency`, `.komponent`) and binaries from `kdeps build --to binary` (`NAME-VERSION-os-arch`) stay out, so packaging again in the same folder does not carry them. The [databases of the project](/workflow/databases#keep-the-data-when-you-deploy) stay out too: they have the data of your computer.

## Step 3: build Docker image

Build a Docker image from the package:

```bash
kdeps build dist/my-agent-1.0.0.kdeps \
  --tag registry.example.com/my-agent:v1.0.0
docker push registry.example.com/my-agent:v1.0.0
```

No Dockerfile needed - kdeps generates a multi-stage build from your workflow config. GPU support is a flag away:

```bash
kdeps build dist/my-agent-1.0.0.kdeps \
  --tag registry.example.com/my-agent:v1.0.0-gpu \
  --gpu cuda
docker push registry.example.com/my-agent:v1.0.0-gpu
```

See [Docker deployment](/deploy/docker) for base OS selection, offline mode, and custom image configuration.

## Step 4: deploy to Kubernetes

Make the secret with the API token once for each cluster. A pod does not start without it. Then generate the manifests and apply them:

```bash
kubectl create secret generic my-agent-auth --from-literal=api-token="$(openssl rand -hex 32)"

kdeps build --to k8s dist/my-agent-1.0.0.kdeps \
  --image registry.example.com/my-agent:v1.0.0 \
  --output k8s.yaml

kubectl apply -f k8s.yaml
```

By default the manifest is a Knative Service that scales to zero. `deploy.scale` selects KEDA or a fixed Deployment instead.

See [Kubernetes deployment](/deploy/kubernetes) for the manifest structure, health checks and scale settings.

## CI/CD pipeline example

These examples deploy a tag. For the check of each pull request, `kdeps export ci` writes the file: see [Work on an agent in a team](/workflow/teams).

### GitHub Actions

Make these secrets in the settings of the repository: `REGISTRY` (such as `ghcr.io/my-org`), `REGISTRY_HOST` (such as `ghcr.io`), `REGISTRY_USER`, `REGISTRY_PASSWORD`, and `KUBE_CONFIG` (the text of a kubeconfig file).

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
        run: |
          curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
          echo "$HOME/.local/bin" >> "$GITHUB_PATH"

      - name: Validate
        run: kdeps validate --skip-env --format github

      - name: Package
        run: kdeps build --to package . --output dist/

      - name: Build and Push
        run: |
          echo "${{ secrets.REGISTRY_PASSWORD }}" |
            docker login ${{ secrets.REGISTRY_HOST }} -u "${{ secrets.REGISTRY_USER }}" --password-stdin
          kdeps build dist/*.kdeps \
            --tag ${{ secrets.REGISTRY }}/my-agent:${{ github.ref_name }}
          docker push ${{ secrets.REGISTRY }}/my-agent:${{ github.ref_name }}

      - name: Deploy to K8s
        run: |
          kdeps build --to k8s dist/*.kdeps \
            --image ${{ secrets.REGISTRY }}/my-agent:${{ github.ref_name }} \
            --output k8s.yaml
          echo "${{ secrets.KUBE_CONFIG }}" > "$RUNNER_TEMP/kubeconfig"
          kubectl --kubeconfig "$RUNNER_TEMP/kubeconfig" apply -f k8s.yaml
```

### GitLab CI

The runner needs `curl`, `docker` and `kubectl`, and a [Kubernetes connection](https://docs.gitlab.com/user/clusters/agent/ci_cd_workflow/) for the last line. GitLab sets the `CI_` variables.

```yaml
# .gitlab-ci.yml
deploy:
  stage: deploy
  only:
    - tags
  script:
    - curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh
    - export PATH="$HOME/.local/bin:$PATH"
    - echo "$CI_REGISTRY_PASSWORD" | docker login "$CI_REGISTRY" -u "$CI_REGISTRY_USER" --password-stdin
    - kdeps validate --skip-env workflow.yaml
    - kdeps build --to package . --output dist/
    - kdeps build dist/*.kdeps --tag $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG
    - docker push $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG
    - kdeps build --to k8s dist/*.kdeps --image $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG --output k8s.yaml
    - kubectl apply -f k8s.yaml
```

## See also

- [Docker deployment](/deploy/docker) - image build details, base OS, GPU support
- [Kubernetes deployment](/deploy/kubernetes) - manifest structure, health checks
- [Standalone binaries](/deploy/binaries) - single-binary edge exports
- [LLM server appliance](/llm-server/) - shared inference server
- [CLI packaging commands](/reference/deploy/cli) - all bundle and export commands
