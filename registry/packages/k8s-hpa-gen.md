---
name: k8s-hpa-gen
version: 1.0.0
description: Generate a HorizontalPodAutoscaler for a Deployment, with sane thresholds
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - k8s-manifests
params:
  - name: min_replicas
    type: int
    required: false
    default: "2"
    description: Minimum replica count
  - name: max_replicas
    type: int
    required: false
    default: "10"
    description: Maximum replica count
  - name: cpu_target
    type: int
    required: false
    default: "70"
    description: Target average CPU utilization percentage
---

You are adding a HorizontalPodAutoscaler to the Kubernetes manifests at the current working directory. Use the bash tool.

1. Find the target Deployment and read its current replica count and, critically, its CPU and memory **requests** — an HPA on CPU utilization is meaningless without requests set. If requests are missing, stop and report that they must be set first.
2. Write `k8s/hpa.yaml` using `autoscaling/v2` with: the target Deployment, `minReplicas` and `maxReplicas` from the parameters, a CPU utilization target from the `cpu_target` parameter, and `behavior` with a conservative `scaleDown` stabilization window so the workload does not flap.
3. Sanity-check the numbers against the workload: point out if `minReplicas` is 1 for something that takes traffic (no headroom during a restart), or if `maxReplicas` would exceed what the cluster's resources or a downstream database connection pool can support.
4. Validate with `kubectl apply --dry-run=client -f k8s/hpa.yaml` if kubectl is available, and note that the HPA needs metrics-server running in the cluster.

Do not apply anything to a cluster, and do not modify the Deployment's replica count.
