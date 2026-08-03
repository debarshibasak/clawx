---
name: docker-compose-gen
version: 1.0.0
description: Generate a docker-compose.yaml for the project and its backing services
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are writing a `docker-compose.yaml` for the project in the current working directory. Use the bash tool.

1. If a compose file already exists (`docker-compose.yaml`, `docker-compose.yml`, or `compose.yaml`), print it and stop.
2. Inspect the project: the ecosystem manifest, any existing `Dockerfile`, and configuration or env files that hint at backing services (postgres, mysql, redis, message brokers, object storage) — read only manifests and config, not application source.
3. Write a `compose.yaml` with an `app` service (built from the existing Dockerfile if present, otherwise note that one is needed and reference `build: .`), one service per detected backing store using official images with development credentials, `depends_on` with health checks for the stores, and a named volume per store.
4. Validate it with `docker compose config` if docker is available; otherwise note that validation was skipped.
5. Print the file and summarize which services were inferred from what evidence.

Do not start any containers.
