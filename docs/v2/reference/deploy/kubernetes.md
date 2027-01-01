# Kubernetes deployment reference

This page lists every field and option. The [overview](/deploy/kubernetes) shows what it does and a first example.


`kdeps build --to k8s` writes Kubernetes manifests from your `workflow.yaml`. `deploy.scale` selects the output. An agent that a request can wake scales to zero with Knative by default.

## Quick start

```bash
# Generate manifests and print to stdout
kdeps build --to k8s examples/chatbot

# Save to a file and apply
kdeps build --to k8s examples/chatbot --output k8s.yaml
kubectl apply -f k8s.yaml
```

After the manifests, `kdeps build --to k8s` prints the rest on stderr: the
`kdeps build` line that makes the image (it takes the project directory),
a `kubectl create secret generic` line for each secret the manifests read
(the API token comes from `kdeps config --token`), and the `kubectl apply`
line.

```text
Next:
  kdeps build examples/chatbot   # builds chatbot:1.0.0: push it to your registry (--image names it)
  kubectl create secret generic chatbot-auth --from-literal=api-token="$(kdeps config --token)"
  kubectl apply -f k8s.yaml   # a Knative Service: the cluster needs Knative Serving
```

## Command reference

```bash
kdeps build --to k8s [path] [flags]
```

**Arguments:**
- `path` - Directory containing `workflow.yaml`, a `workflow.yaml` file directly, or a `.kdeps` package

**Flags:**

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--image` | `-i` | Container image to use | `{name}:{version}` from workflow |
| `--output` | `-o` | Output file path | stdout |
| `--network-policy` | | Also generate a NetworkPolicy restricting ingress to the configured ports | Off (or `runtime.networkPolicy`) |

**Examples:**

```bash
# Stdout output using default image name
kdeps build --to k8s examples/chatbot

# Custom image from a private registry
kdeps build --to k8s examples/chatbot --image registry.example.com/chatbot:v1.2.0

# Save directly to a file
kdeps build --to k8s examples/chatbot --output k8s.yaml

# Full example with all flags
kdeps build --to k8s examples/chatbot \
  --image registry.example.com/chatbot:v1.2.0 \
  --output k8s.yaml
```

## Scale to zero

`deploy.scale` sets how many pods run. With `min: 0`, the agent scales to zero: a request starts a pod, and the pod stops after `idle`. With no `deploy.scale`, a workflow that one HTTP port can wake scales to zero. Any other workflow runs one pod (a `Deployment` with `replicas: 1`).

```yaml
# workflow.yaml
deploy:
  apiServer:
    portNum: 8080
  scale:
    min: 0            # 0 = scale to zero, the first request wakes a pod
    max: 5            # highest pod count; 0 or unset = no limit
    idle: 5m          # keep the last pod 5m after the last request
    engine: knative   # knative (default) or keda
  limits:
    timeout: 60s      # also the Knative request timeout (timeoutSeconds)
    concurrency: 4    # requests per pod (Knative containerConcurrency, KEDA targetValue)
```

| `deploy.scale` | Output |
|---|---|
| `min: 0`, `engine: knative` (default) | Knative `Service` (`serving.knative.dev/v1`) |
| `min: 0`, `engine: keda` | `Deployment`, `Service` and KEDA `HTTPScaledObject` (`http.keda.sh/v1alpha1`) |
| `min` equal to `max` (1 or more) | `Deployment` with `replicas: <min>` and a `Service` (no autoscaler) |

Your cluster must run the engine:

- **Knative:** install Knative Serving and a network layer (for example Kourier). The Knative activator holds the first request while the pod starts. `kubectl get ksvc` shows the address of the agent. Knative reads the image from its registry before the first pod starts, so an image that is only on the node (`kind load docker-image`) needs its registry in `registries-skipping-tag-resolving` of the `config-deployment` ConfigMap (`index.docker.io` for a name with no registry).
- **KEDA:** install KEDA and the KEDA HTTP add-on. Send traffic through the KEDA HTTP interceptor service (`keda-add-ons-http-interceptor-proxy`, port 8080, in the namespace of the add-on), not to the Service of the agent: a call to that Service gets no answer while there is no pod. The interceptor holds the first request while the pod starts.

The cluster scales the pods, so each pod serves its port directly: the manifests set `KDEPS_SCALE_DIRECT=1`.

All three outputs were run on a throwaway cluster with a new project and the default model: a fixed count, Knative Serving with Kourier, and KEDA 2.21 with HTTP add-on 0.16. With `idle: 30s`, the last pod went away in less than 3 minutes, and the next call got its answer in about 10 seconds. An agent with [a model server in the same cluster](/reference/llm-server/#kubernetes) was run too, with llama3.2 on the processor. An image with a GPU (`--gpu`) was not run on a cluster.

`min: 0` needs one HTTP port to wake on. `kdeps build --to k8s` fails, and names the cause, when:

- the workflow has no `apiServer` and no `webServer`;
- `apiServer` and `webServer` use different ports;
- the workflow has a `listen:` listener, also a webhook (a webhook wakes from zero on one machine only);
- `engine` is `knative` and `networkPolicy` is on.

`kdeps validate` fails for the first two, and for a listener that is not a webhook.

For these workflows, set `min` equal to `max` for a fixed count.

A long job in one request (an agent loop that runs for an hour) needs `deploy.limits.timeout`: Knative ends a request after its revision timeout, 300s unless the cluster sets another. kdeps writes `limits.timeout` as `timeoutSeconds`, and the cluster's `max-revision-timeout-seconds` must allow it.

## Workflow configuration

Configure Kubernetes-specific settings in `workflow.yaml` under `runtime`:

```yaml
# workflow.yaml
deploy:
  apiServer:
    portNum: 8080
  scale:
    min: 3          # a fixed count: min equal to max writes a Deployment
    max: 3
  runtime:
    # CPU and memory limits/requests
    resources:
      cpuLimit: "1000m"
      memoryLimit: "1Gi"
      cpuRequest: "250m"
      memoryRequest: "256Mi"

    # Env vars mapped to container environment
    env:
      APP_MODE: production
      DATABASE_HOST: db-service      # no password here: this text is written into the manifest and the image

    # Opt in to a NetworkPolicy that restricts pod ingress to the
    # configured server ports. Egress stays unrestricted so chat, http,
    # and sql resources (including components such as web_search) can reach external services.
    networkPolicy: true
```

### Ports

kdeps gets the ports from your workflow settings:

| Setting | Port name in manifest | Description |
|---------|-----------------------|-------------|
| `apiServer:` with `portNum` | `api` | REST API server |
| `webServer:` with `portNum` | `web` | Web server. When it has the same port as the API server (the default), the manifest has only the port `api`, and the pages are on it |
| `installOllama: true` (or `KDEPS_DEFAULT_BACKEND=ollama` with chat resources) | `backend` | Ollama LLM backend (11434). The Service names the port, but Ollama listens on `127.0.0.1` in the pod, so other pods get no answer |

Chat resources on the default `file` backend need no backend port: the
llamafile self-serves on localhost inside the pod.

kdeps makes ports, probes, and NetworkPolicy rules from this configuration. It opens only the ports that the workflow serves. A workflow with no `apiServer` or `webServer` (for example a file workflow) gets no container ports and no probes.

### Resources

When you set `resources`, the manifest includes `limits` and `requests`:

```yaml
# workflow.yaml
deploy:
  runtime:
    resources:
      cpuLimit: "500m"
      memoryLimit: "512Mi"
      cpuRequest: "100m"
      memoryRequest: "128Mi"
```

If you do not set `resources`, kdeps writes no `resources:` block (Kubernetes defaults apply).

## Generated manifests

With a fixed count (`min` equal to `max`), `kdeps build --to k8s` writes a Deployment and a Service, separated by `---` (plus a NetworkPolicy when opted in). The examples below leave out the `securityContext` blocks and the variables that read the [auth tokens](#auth-tokens). `kdeps build --to k8s .` shows the whole file.

## Deployment

```yaml
# k8s.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: chatbot
  labels:
    app: chatbot
    version: 1.0.0
    kdeps-component: "true"
spec:
  replicas: 3
  selector:
    matchLabels:
      app: chatbot
  template:
    metadata:
      labels:
        app: chatbot
    spec:
      terminationGracePeriodSeconds: 90  # the requests in progress finish first
      containers:
      - name: chatbot
        image: registry.example.com/chatbot:v1.0.0
        lifecycle:
          preStop:
            exec:
              command: ["sleep", "5"]
        ports:
        - containerPort: 8080
          name: api
        env:
        - name: APP_MODE
          value: "production"
        resources:
          limits:
            cpu: "1000m"    # hard cap -- container is throttled at this limit
            memory: "1Gi"   # hard cap -- container is OOM-killed if exceeded
          requests:
            cpu: "250m"     # guaranteed allocation used for scheduling
            memory: "256Mi" # guaranteed allocation used for scheduling
        readinessProbe:     # traffic is held until this passes
          httpGet:
            path: /health
            port: api       # named port -- follows apiServer.portNum automatically
          initialDelaySeconds: 10  # wait 10s after start before first probe
          periodSeconds: 10        # re-probe every 10s
        livenessProbe:      # container is restarted if this fails
          httpGet:
            path: /health
            port: api
          initialDelaySeconds: 30  # longer grace period than readiness
          periodSeconds: 30        # re-probe every 30s
```

When the cluster stops a pod (an update, a smaller count), the pod serves for 5 more seconds, so that a request that is already on its way gets an answer. The requests in progress then get [`deploy.limits.drain`](/reference/workflow/configuration#run-limits) to finish (60s by default). `kdeps build --to k8s` sets `terminationGracePeriodSeconds` to fit. Knative uses its own limit, `timeoutSeconds`.

## Service

```yaml
# k8s.yaml
apiVersion: v1
kind: Service
metadata:
  name: chatbot
  labels:
    app: chatbot
spec:
  selector:
    app: chatbot
  ports:
  - name: api
    port: 8080
    targetPort: api
  type: ClusterIP
```

Probes follow what the workflow serves:

| Workflow serves | Probes |
|---|---|
| API server | HTTP `/health` on the `api` port |
| web server only | TCP on the `web` port (no `/health` endpoint) |
| neither | none |

## NetworkPolicy (opt-in)

Set `runtime.networkPolicy: true` in `workflow.yaml` (or pass `--network-policy` at export time) to append a NetworkPolicy. The policy permits ingress only on the ports that the workflow serves. It denies all other ingress. Egress has no limits, intentionally. As a result, `chat` and the `http_request`, `web_search`, and `sql` components can connect to external services.

```yaml
# k8s.yaml (appended when networkPolicy is enabled)
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: chatbot
  labels:
    app: chatbot
    kdeps-component: "true"
spec:
  podSelector:
    matchLabels:
      app: chatbot
  policyTypes:
  - Ingress          # egress is not listed, so it stays unrestricted
  ingress:
  - ports:
    - protocol: TCP
      port: 8080     # only the configured apiServer port accepts traffic
```

The Ollama backend port (11434) is never opened for ingress: Ollama binds `127.0.0.1` inside the pod, so it is only reachable from within the pod regardless. A workflow with no `apiServer` or `webServer` gets a policy with no ingress rules at all - all ingress denied.

Your cluster must run a CNI that enforces NetworkPolicy (for example, Calico or Cilium). On a cluster without such a CNI, the cluster accepts the policy, but the policy has no effect.

## Auth tokens

When you configure `apiServer`, the Deployment refers to auth tokens in a Kubernetes Secret (never in `runtime.env`):

```yaml
# deploy/auth-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: chatbot-auth
type: Opaque
stringData:
  api-token: "your-api-secret"
  management-token: "your-mgmt-secret"   # optional; omit if you do not use /_kdeps/*
```

The generated Deployment expects `secretKeyRef.name` to be `{metadata.name}-auth` with keys `api-token` and `management-token` (management is optional). Create the Secret before you apply the Deployment:

```bash
kubectl apply -f deploy/auth-secret.yaml
kdeps build --to k8s examples/chatbot --output k8s.yaml
kubectl apply -f k8s.yaml
```

## Env secrets

Secret-like keys in `runtime.env` (for example `OPENAI_API_KEY`) are not baked into the manifest. kdeps knows them by the name only: a value such as a database address with a password under a name like `DATABASE_URL` is written as plain text, and a kdeps release after 3.48.0 warns about it. `kdeps build` stops with an error for a secret-like name. Export emits `secretKeyRef` entries against `{metadata.name}-env` instead:

```yaml
# deploy/env-secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: chatbot-env
type: Opaque
stringData:
  OPENAI_API_KEY: "sk-..."
```

```bash
kubectl apply -f deploy/env-secret.yaml
```

Each `secret('NAME')` the workflow reads is passed the same way, as `KDEPS_SECRET_<NAME>` from `{metadata.name}-env` (see [Secrets](/reference/workflow/secrets#where-secret-name-looks)). So is each token of a [connector](/reference/resources/connectors), each API key of a cloud model, and each `env('NAME')` with no default. The next steps print the line that creates them all:

```bash
kubectl create secret generic chatbot-env --from-literal=GITHUB_TOKEN=VALUE --from-literal=KDEPS_SECRET_SHOP_KEY=VALUE
```

## Pod securityContext

An image from `kdeps build` runs as a user with a number that is not 0 (`101` on Alpine, `999` on Ubuntu). Kubernetes needs that number to start a pod with `runAsNonRoot`. An older image names its user, and the pod stops with `CreateContainerConfigError` (`image has non-numeric user (kdeps)`): run `kdeps upgrade`, then build the image again.

Pod `securityContext` defaults include `runAsNonRoot: true`, `seccompProfile.type: RuntimeDefault`, and `capabilities.drop: ["ALL"]`. The pod also sets `automountServiceAccountToken: false`, because kdeps workloads never call the Kubernetes API.

## Typical workflow

```bash
# 1. Build the Docker image
kdeps build examples/chatbot --tag registry.example.com/chatbot:v1.0.0

# 2. Push to registry
docker push registry.example.com/chatbot:v1.0.0

# 3. Generate manifests with the pushed image
kdeps build --to k8s examples/chatbot \
  --image registry.example.com/chatbot:v1.0.0 \
  --output k8s.yaml

# 4. Make the Secret with the API token (the pod does not start without it)
kubectl create secret generic chatbot-auth --from-literal=api-token="$(openssl rand -hex 32)"

# 5. Apply to your cluster
kubectl apply -f k8s.yaml

# 6. Verify (Knative, the default)
kubectl get ksvc chatbot
```

## Example: k8s-deployment

The `examples/k8s-deployment/` directory contains a full workflow demonstrating Kubernetes settings:

```bash
kdeps build --to k8s examples/k8s-deployment --image my-registry/k8s-example:1.0.0
```

See `examples/k8s-deployment/README.md` for details.

## LLM appliance manifests

Agent manifests use `kdeps build --to k8s` (this page). For an inference-only Deployment + Service:

```bash
kdeps model-server export k8s --engine ollama --image REG/llm:1 --model llama3.2 -o llm.yaml
kubectl apply -f llm.yaml
```

An agent in the cluster gets the address of the server from `runtime.env`. See [LLM server on Kubernetes](/reference/llm-server/#kubernetes).

## HTTPS / custom domain

Two patterns:

1. **Ingress TLS** (cert-manager / cloud LB) - terminate TLS at the Ingress. Keep kdeps on HTTP inside the cluster (recommended for most clusters).
2. **In-pod Let's Encrypt** - set `deploy.letsEncrypt.domain`, listen on 443, expose Service ports 80/443, and mount a PVC at `cacheDir`.

```yaml
deploy:
  letsEncrypt:
    domain: api.example.com          # cert hostname; its A/AAAA record must point here
    email: ops@example.com           # Let's Encrypt registration email
    cacheDir: /var/lib/kdeps/letsencrypt   # ACME keys + certs; persist it so renewals survive restarts
  apiServer:
    hostIp: "0.0.0.0"                # listen on every interface
    portNum: 443                     # HTTPS + TLS-ALPN-01; also open port 80 for HTTP-01
```

Full guide: [TLS and HTTPS (custom domains)](/deploy/tls-https).

## See also

- [Docker deployment](/deploy/docker) - build Docker images for your workflows
- [Standalone binaries](/deploy/binaries) - self-contained binaries for edge deployment
- [LLM server appliance](/llm-server/) - inference-only deployment
- [CLI reference](/reference/cli) - full command reference
