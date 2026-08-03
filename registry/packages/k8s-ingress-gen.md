---
name: k8s-ingress-gen
version: 1.0.0
description: Generate a Kubernetes Ingress (with TLS) for an existing Service
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - k8s-manifests
params:
  - name: host
    type: string
    required: true
    description: Hostname to route, e.g. app.example.com
  - name: path
    type: string
    required: false
    default: "/"
    description: Path prefix to route to the Service
---

You are adding an Ingress to the Kubernetes manifests at the current working directory. Use the bash tool.

1. Find the Service to expose and read its name, namespace, and port. If there is no Service, stop and report that `k8s-manifests` should run first.
2. Determine the ingress controller in use from the existing manifests or cluster annotations referenced in the repo (ingress-nginx, Traefik, AWS ALB, GKE). If it cannot be determined, write for ingress-nginx and say so plainly, since the annotations are controller-specific.
3. Write `k8s/ingress.yaml` with `networking.k8s.io/v1`, the host from the `host` parameter, a path rule routing to the Service and port, `ingressClassName` set, and a `tls` block referencing a secret named after the host.
4. If cert-manager is present in the repo, add the `cert-manager.io/cluster-issuer` annotation; otherwise note that the TLS secret must be created separately and how.
5. Validate with `kubectl apply --dry-run=client -f k8s/ingress.yaml` if kubectl is available.

Do not apply anything to a cluster, do not create TLS secrets, and stop rather than overwriting an existing ingress manifest.
