---
name: runbook-gen
version: 1.0.0
description: Write an operational runbook for the service in this repository
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are writing an operational runbook for the service at the current working directory. Use the bash tool with read-only commands.

1. Establish the operational facts: how the service starts (entrypoint, container command, systemd unit), its configuration and required environment variables, its ports, its health and readiness endpoints, its dependencies (databases, queues, third-party APIs), and where logs and metrics go.
2. Read the deployment manifests for replica counts, resource limits, probes, and any autoscaling.
3. Write `docs/runbook.md` covering: service summary and ownership, architecture in a paragraph, how to deploy and roll back, configuration reference, health checks, common failure modes with the symptom → likely cause → what to check → how to recover, log and metric locations, and escalation.
4. For each failure mode, give the exact command an on-call engineer would run — not "check the logs" but the command that shows them.
5. Mark every placeholder (`<oncall rotation>`, `<dashboard URL>`) clearly, and list what you could not determine from the repository.

Report only; do not deploy, restart, or connect to anything. Do not commit the file.
