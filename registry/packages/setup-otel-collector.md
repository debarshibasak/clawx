---
name: setup-otel-collector
version: 1.0.0
description: Run an OpenTelemetry Collector in Docker with the default OTLP pipeline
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
    default: "4317"
    description: Host port to publish OpenTelemetry Collector on
  - name: tag
    type: string
    required: false
    default: "0.113.0"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-otel-collector"
    description: Name for the created container
  - name: http_port
    type: int
    required: false
    default: "4318"
    description: Host port for the OTLP/HTTP receiver
---

You are starting a local OpenTelemetry Collector instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:4317 -p {{.http_port}}:4318 otel/opentelemetry-collector-contrib:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `docker logs {{.container_name}}` and look for `Everything is ready` with no repeated errors.
6. Report how to connect: point an OTLP exporter at `localhost:{{.port}}` (gRPC) or `http://localhost:{{.http_port}}` (HTTP); the image's default pipeline logs what it receives, which you can watch with `docker logs -f {{.container_name}}`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

The image ships a default config that accepts OTLP and exports to the debug logger — enough to confirm instrumentation works. Forwarding to a real backend needs a custom config, which this package does not write. Also check the HTTP port is free in step 3.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
