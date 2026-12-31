# Kubernetes deployment

`kdeps build --to k8s` writes Kubernetes manifests from your `workflow.yaml`. An agent with an API scales to zero by default: a request starts a pod, and the pod stops when it is idle.

```yaml
# workflow.yaml
deploy:
  scale:
    min: 0            # default; the first request wakes a pod (Knative)
    max: 5
    idle: 5m          # keep the last pod 5m after the last request
```

## The steps

```bash
cd my-agent
kdeps build --to k8s . --output k8s.yaml
```

The command writes the file and prints the next three steps for your project:

```text
Kubernetes manifests written to k8s.yaml
Next:
  kdeps build .   # builds my-agent:1.0.0: push it to your registry (--image names it)
  kubectl create secret generic my-agent-auth --from-literal=api-token="$(kdeps config --token)"
  kubectl apply -f k8s.yaml   # a Knative Service: the cluster needs Knative Serving
```

1. **Build the image** and push it to a registry that the cluster can read. See [Docker](/deploy/docker).
2. **Make the secret.** The pod reads the API token from it.
3. **Apply the file.**

`kdeps config --token` prints the token that `kdeps run` made. If it says `no api auth token yet`, use a token of your own, for example `"$(openssl rand -hex 32)"`.

Give the address of the pushed image with `--image`:

```bash
kdeps build --to k8s . --image myregistry/my-agent:1.0.0 --output k8s.yaml
```

## What the file has

`deploy.scale` selects it:

| `deploy.scale` | The file has | The cluster needs |
| :--- | :--- | :--- |
| `min: 0` (the default) | A Knative Service that scales to zero | Knative Serving |
| `min: 0` and `engine: keda` | A Deployment, a Service and a KEDA `HTTPScaledObject` | KEDA and its HTTP add-on |
| `min` equal to `max` | A Deployment with that number of pods, and a Service | Nothing more |

- With scale to zero, the first request waits while a pod starts.
- A Deployment gets a `ClusterIP` Service, which only the cluster can reach.
- If your cluster has no Knative and no KEDA, set `min` and `max` to the same number.

::: warning A Knative Service can be public
A Knative Service gets an address from the Knative of your cluster. The address is public when the cluster has a public domain: the API token is then the only guard. The manifest sets no highest number of pods unless you set `max`.
:::

## Try it on your computer

A throwaway cluster from [kind](https://kind.sigs.k8s.io/) needs no registry. kind has no Knative, so set `min` and `max` of `deploy.scale` to `1` first. For scale to zero on kind, install Knative or KEDA as the [reference](/reference/deploy/kubernetes#scale-to-zero) says:

```bash
kdeps build .
kdeps build --to k8s . --output k8s.yaml
kind create cluster
kind load docker-image my-agent:1.0.0      # puts the image into the cluster
kubectl create secret generic my-agent-auth --from-literal=api-token="$KDEPS_API_AUTH_TOKEN"
kubectl apply -f k8s.yaml
kubectl rollout status deployment/my-agent
kubectl port-forward service/my-agent 16395:16395
```

The agent then answers on `http://localhost:16395`, as it does with `kdeps run`. `kind delete cluster` removes the cluster.

## Data

A pod keeps no files. When the agent stores data in a [database of its own](/workflow/databases), give it a database server: `kdeps build --to k8s` prints how.

## Read next

- [Kubernetes deployment reference](/reference/deploy/kubernetes) - every key, option and detail
- [Docker deployment](/deploy/docker) - build Docker images for your workflows
- [Standalone binaries](/deploy/binaries) - self-contained binaries for edge deployment
