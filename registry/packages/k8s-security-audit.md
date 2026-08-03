---
name: k8s-security-audit
version: 1.0.0
description: Audit Kubernetes manifests against security and reliability best practices
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kubeconform
params: []
---

You are auditing the Kubernetes manifests in the project at the current working directory. Use the bash tool with read-only commands.

1. Find every manifest — raw YAML, Helm chart templates (render with `helm template`), and kustomize overlays (render with `kustomize build`). Audit the rendered output, not the templates.
2. Validate structure with `kubeconform` if available, then audit each workload for:
   - `securityContext`: `runAsNonRoot`, no `privileged`, `allowPrivilegeEscalation: false`, read-only root filesystem, dropped capabilities;
   - resource requests and limits set on every container;
   - liveness and readiness probes;
   - image tags pinned to a digest or version rather than `latest`;
   - secrets mounted from `Secret` objects rather than inline env values, and no literal credentials in the YAML;
   - `hostNetwork`, `hostPID`, and `hostPath` mounts;
   - service accounts: default SA with `automountServiceAccountToken`, or over-broad RBAC;
   - `NetworkPolicy` presence for namespaces that handle traffic.
3. Report per workload with severity, what an attacker or an outage would do with each gap, and the exact YAML change that fixes it.

Report only. Never connect to a cluster, never `kubectl apply`, and if a manifest contains a literal secret, name the field without printing the value.
