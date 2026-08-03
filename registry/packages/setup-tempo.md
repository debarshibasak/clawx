---
name: setup-tempo
version: 1.0.0
description: Run a local Grafana Tempo tracing backend in Docker
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-docker
params:
  - name: port
    type: int
    required: false
    default: "3200"
    description: Host port to publish Grafana Tempo on
  - name: tag
    type: string
    required: false
    default: "2.6.1"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-tempo"
    description: Name for the created container
  - name: otlp_port
    type: int
    required: false
    default: "4317"
    description: Host port for the OTLP gRPC receiver
---

You are starting a local Grafana Tempo instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:3200 -p {{.otlp_port}}:4317 -v "$PWD/clawx-tempo/tempo.yaml:/etc/tempo.yaml:ro" grafana/tempo:{{.tag}} -config.file=/etc/tempo.yaml`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}/ready`.
   Tempo needs a config file. Before step 4, create `clawx-tempo/tempo.yaml` in the current directory with a minimal config: an OTLP gRPC receiver on `0.0.0.0:4317`, the local filesystem storage backend under `/var/tempo`, and the HTTP server on port 3200. If `clawx-tempo/` already exists, stop and report instead of overwriting it.
6. Report how to connect: send OTLP gRPC spans to `localhost:{{.otlp_port}}` and query Tempo at http://localhost:{{.port}} or through Grafana. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

This is the one bind mount this package makes, and it is read-only. Also check the OTLP port is free in step 3.

Do not bind-mount anything other than the config file shown above, and do not change the flags beyond what is written here.
