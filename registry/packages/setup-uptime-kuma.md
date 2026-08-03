---
name: setup-uptime-kuma
version: 1.0.0
description: Run Uptime Kuma, a self-hosted uptime monitor, in Docker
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
    default: "3001"
    description: Host port to publish Uptime Kuma on
  - name: tag
    type: string
    required: false
    default: "1"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-uptime-kuma"
    description: Name for the created container
---

You are starting a local Uptime Kuma instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:3001 louislam/uptime-kuma:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}} -o /dev/null`.
6. Report how to connect: http://localhost:{{.port}}, where the first-run screen creates the admin account. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Do not create monitors or an account — the user sets those up in the UI.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
