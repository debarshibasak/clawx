---
name: kustomize-overlays
version: 1.0.0
description: Restructure Kubernetes manifests into a kustomize base with environment overlays
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kustomize
params:
  - name: environments
    type: string
    required: false
    default: "dev,staging,prod"
    description: Comma-separated overlay environments to create
---

You are introducing kustomize overlays to the Kubernetes manifests at the current working directory. Use the bash tool.

1. Find the existing manifests. If a `kustomization.yaml` already exists at the root, report the current structure and stop.
2. Create `k8s/base/` holding the manifests as they are plus a `kustomization.yaml` listing them, and `k8s/overlays/<env>/` for each environment in the `environments` parameter.
3. Each overlay gets a `kustomization.yaml` with a `namePrefix` or `namespace`, environment-specific `replicas`, an image tag override via `images:`, and strategic-merge patches for what genuinely differs — resources, env vars, ingress host. Keep the diff between overlays small; anything identical belongs in the base.
4. Do not put secret values in any overlay. Reference existing `Secret` objects, or use `secretGenerator` with `envs:` pointing at a gitignored file, and say so in the report.
5. Verify every overlay renders: `kustomize build k8s/overlays/<env>` for each, and diff the outputs so the user can see exactly what varies per environment.

Never apply anything to a cluster. Leave the original manifests in place until the user has reviewed the new structure.
