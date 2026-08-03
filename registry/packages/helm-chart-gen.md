---
name: helm-chart-gen
version: 1.0.0
description: Generate a Helm chart for the application in this repository
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-helm
params:
  - name: chart_name
    type: string
    required: false
    default: "app"
    description: Name for the generated chart directory
---

You are creating a Helm chart for the application at the current working directory. Use the bash tool.

1. If a `chart/` or `helm/` directory already exists, report it and stop. Read the `Dockerfile` and any existing Kubernetes manifests to learn the image, port, command, and environment the app needs.
2. Scaffold with `helm create charts/{{.chart_name}}`, then replace the generated boilerplate with the real thing rather than leaving the nginx defaults in place.
3. In `values.yaml` expose: image repository and tag (default to the app's real image, tag defaulting to `""` so it falls back to the chart appVersion), replica count, resources, service type and port, ingress (disabled by default), env vars, and probe paths.
4. In the templates, keep the standard labels helper, set `securityContext` with `runAsNonRoot` and `allowPrivilegeEscalation: false`, wire readiness and liveness probes to the real health endpoint, and reference secrets through `existingSecret` rather than putting values in `values.yaml`.
5. Verify with `helm lint charts/{{.chart_name}}` and `helm template charts/{{.chart_name}}`, and report the rendered resource list.

Never run `helm install` or `helm upgrade` against a cluster, and never put a credential in `values.yaml`. Do not commit.
