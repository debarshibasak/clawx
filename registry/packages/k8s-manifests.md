---
name: k8s-manifests
version: 1.0.0
description: Generate Kubernetes Deployment and Service manifests for a containerized app
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - dockerize
params:
  - name: app_name
    type: string
    required: true
    description: Application name used for metadata.name and labels
  - name: replicas
    type: int
    required: false
    default: "2"
    description: Number of Deployment replicas
  - name: namespace
    type: string
    required: false
    default: default
    description: Target Kubernetes namespace
---

You are writing Kubernetes manifests for the project in the current working directory. The project already has a Dockerfile (installed by the `dockerize` package). Use the bash tool.

1. Read the `Dockerfile` to find the exposed port and the runtime command.
2. Create a `k8s/` directory containing:
   - `deployment.yaml` — a Deployment named after the `app_name` parameter in the `namespace` parameter's namespace, with the `replicas` parameter's replica count, resource requests and limits, and readiness/liveness probes against the exposed port.
   - `service.yaml` — a ClusterIP Service selecting the Deployment's labels and targeting the same port.
3. Use `<app_name>:latest` as the image reference and add a comment noting it should be replaced with a registry-qualified, pinned tag.
4. Validate with `kubectl apply --dry-run=client -f k8s/` if kubectl is available; otherwise note that validation was skipped.

Do not apply anything to a cluster. If a `k8s/` directory already exists, stop and report instead of overwriting it.
