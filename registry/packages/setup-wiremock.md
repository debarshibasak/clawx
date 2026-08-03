---
name: setup-wiremock
version: 1.0.0
description: Run a local WireMock HTTP mock server in Docker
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
    default: "8080"
    description: Host port to publish WireMock on
  - name: tag
    type: string
    required: false
    default: "3"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-wiremock"
    description: Name for the created container
---

You are starting a local WireMock instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:8080 wiremock/wiremock:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}/__admin/health`.
6. Report how to connect: define stubs by POSTing to `http://localhost:{{.port}}/__admin/mappings` and call them on the same port; `GET /__admin/requests` shows what was received. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Show one example stub-creation curl command in the report so the user has a starting point.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
