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

These two files deploy each tag that you push, such as `v1.0.0`. For the check of each pull request, `kdeps export ci` writes the file: see [Work on an agent in a team](/workflow/teams).

### Prepare the project and the cluster

Do this once:

1. Put the files of the project in the top folder of the repository.
2. Set a fixed number of pods, which each cluster can run:

   ```yaml
   # workflow.yaml
   deploy:
     scale: {min: 1, max: 1}
   ```

3. Give the cluster the API token, and a login that can read your images:

   ```bash
   kubectl create secret generic my-agent-auth --from-literal=api-token="$(openssl rand -hex 32)"
   kubectl create secret docker-registry registry \
     --docker-server=ghcr.io --docker-username=USER --docker-password=TOKEN
   kubectl patch serviceaccount default -p '{"imagePullSecrets": [{"name": "registry"}]}'
   ```

   `TOKEN` is a GitHub personal access token (classic) with `read:packages`. For GitLab, it is a deploy token with `read_registry`, and the server is `registry.gitlab.com`.

In the files below, `my-agent` is the `name` in `workflow.yaml`. To scale to zero with Knative, leave out step 2, and make the last line `kubectl wait --for=condition=Ready ksvc/my-agent --timeout=180s`.

### GitHub Actions

Make one secret in the settings of the repository: `KUBE_CONFIG`, the text of a kubeconfig file. The image goes to the registry of GitHub, which needs no secret.

```yaml
# .github/workflows/deploy.yml
name: Deploy
on:
  push:
    tags: ['v*']

permissions:
  contents: read
  packages: write   # to push the image

env:
  IMAGE: ghcr.io/${{ github.repository }}:${{ github.ref_name }}   # write it in lowercase if your name has capitals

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

      - name: Build and push the image
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}   # kdeps asks GitHub for the newest releases
        run: |
          echo "$GITHUB_TOKEN" | docker login ghcr.io -u "${{ github.actor }}" --password-stdin
          kdeps build . --tag "$IMAGE"
          docker push "$IMAGE"

      - name: Deploy
        env:
          KUBE_CONFIG: ${{ secrets.KUBE_CONFIG }}
        run: |
          export KUBECONFIG="$RUNNER_TEMP/kubeconfig"
          echo "$KUBE_CONFIG" > "$KUBECONFIG"
          kdeps build --to k8s . --image "$IMAGE" --output k8s.yaml
          kubectl apply -f k8s.yaml
          kubectl rollout status deployment/my-agent --timeout=180s
```

### GitLab CI

Make one CI/CD variable in the settings of the project: `KUBECONFIG`, of the type **File**, with the text of a kubeconfig file. GitLab sets the `CI_` variables. When the build stops with `API rate limit exceeded`, add the variable `GITHUB_TOKEN`: a GitHub token with no permissions. A runner of your own must permit [Docker-in-Docker](https://docs.gitlab.com/ci/docker/using_docker_build/#use-docker-in-docker).

```yaml
# .gitlab-ci.yml
deploy:
  image: docker:29-cli
  services: ['docker:29-dind']
  variables:
    DOCKER_TLS_CERTDIR: /certs
    IMAGE: $CI_REGISTRY_IMAGE:$CI_COMMIT_TAG
  rules:
    - if: $CI_COMMIT_TAG
  script:
    - apk add --no-cache curl kubectl
    - curl -LsSf https://raw.githubusercontent.com/kdeps/kdeps/main/install.sh | sh -s -- -b /usr/local/bin
    - kdeps validate --skip-env
    - echo "$CI_REGISTRY_PASSWORD" | docker login "$CI_REGISTRY" -u "$CI_REGISTRY_USER" --password-stdin
    - kdeps build . --tag "$IMAGE"
    - docker push "$IMAGE"
    - kdeps build --to k8s . --image "$IMAGE" --output k8s.yaml
    - kubectl apply -f k8s.yaml
    - kubectl rollout status deployment/my-agent --timeout=180s
```

## See also

- [Docker deployment](/deploy/docker) - image build details, base OS, GPU support
- [Kubernetes deployment](/deploy/kubernetes) - manifest structure, health checks
- [Standalone binaries](/deploy/binaries) - single-binary edge exports
- [LLM server appliance](/llm-server/) - shared inference server
- [CLI packaging commands](/reference/deploy/cli) - all bundle and export commands
