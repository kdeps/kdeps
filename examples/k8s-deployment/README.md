# Kubernetes Deployment Example

This example demonstrates how to use `kdeps` to generate Kubernetes manifests for your AI workflows.

## Workflow Configuration

The `workflow.yaml` file includes several Kubernetes-specific settings:

- **Scale:** `scale` (`min: 0`, `max: 3`, `idle: 5m`) writes a Knative Service. The agent scales to zero, and the first request starts a pod. Set `engine: keda` for KEDA, or `min` equal to `max` for a fixed count.
- **Resource Limits:** `resources` block specifies CPU and Memory limits and requests. The model runs in the pod, so the pod gets 2 CPUs and 2Gi: with 1 CPU and 1Gi, the model did not answer in time in a test.
- **Environment Variables:** `env` block is automatically mapped to Kubernetes container environment variables.
- **Ports:** `portNum` sets the port of the Kubernetes Service.
- **Health Checks:** `kdeps` automatically generates readiness and liveness probes based on your API port.

## Try it on your computer first

```bash
kdeps run examples/k8s-deployment --dev
```

The model (`llama3.2:1b`, about 1.1 GB) downloads on the first question. In another terminal:

```bash
curl -X POST http://localhost:16395/api/v1/ask \
  -H "Authorization: Bearer $(kdeps config --token)" \
  -H "Content-Type: application/json" \
  -d '{"q": "How do I scale a deployment?"}'
```

The reply has the text of the model in `data.answer`.

## Print the manifests

This needs no cluster and no Docker. From this folder:

```bash
kdeps build --to k8s .
```

It prints a Knative Service with the settings above: `min-scale: "0"`, `max-scale: "3"`, the CPU and memory limits, and the two `env` values. A node of the cluster needs 1 free CPU and 1Gi of free memory for a pod. After the manifest, it prints the commands for the next steps.

- **Another image name:** `--image` sets the image in the manifest.
  ```bash
  kdeps build --to k8s . --image my-registry/k8s-example:1.0.0
  ```
- **A file:** `--output` writes the manifest to a file.
  ```bash
  kdeps build --to k8s . --output deployment.yaml
  ```

The values under `env` are in the manifest as plain text. The `DATABASE_URL` of this example is made up: do not put a real password there.

## Deploy to Kubernetes

The cluster needs [Knative Serving](https://knative.dev/docs/install/), because `scale.min` is 0. With `min` equal to `max`, kdeps writes a Deployment and a Service, and the cluster needs nothing extra.

```bash
# 1. The image. Push it to a registry that your cluster reads.
kdeps build . --tag my-registry/k8s-example:1.0.0
docker push my-registry/k8s-example:1.0.0

# 2. The API token, as a Secret that the manifest names
kubectl create secret generic k8s-example-auth \
  --from-literal=api-token="$(kdeps config --token)"

# 3. The manifest
kdeps build --to k8s . --image my-registry/k8s-example:1.0.0 --output deployment.yaml
kubectl apply -f deployment.yaml
```

See [Deploy to Kubernetes](https://kdeps.com/deploy/kubernetes) for each step, with KEDA and a fixed number of pods.
