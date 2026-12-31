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

With scale to zero, the first request waits while a pod starts. A Knative Service gets an address from the Knative of your cluster, which is public when the cluster has a public domain: the API token is then the only guard. The manifest sets no highest number of pods unless you set `max`. A Deployment gets a `ClusterIP` Service, which only the cluster can reach. If your cluster has no Knative and no KEDA, set `min` and `max` to the same number.

## Data

A pod keeps no files. When the agent stores data in a [database of its own](/workflow/databases), give it a database server: `kdeps build --to k8s` prints how.

## Read next

- [Kubernetes deployment reference](/reference/deploy/kubernetes) - every key, option and detail
- [Docker deployment](/deploy/docker) - build Docker images for your workflows
- [Standalone binaries](/deploy/binaries) - self-contained binaries for edge deployment
