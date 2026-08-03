---
name: setup-temporal
version: 1.0.0
description: Run a local Temporal dev server in Docker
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
    default: "7233"
    description: Host port to publish the Temporal dev server on
  - name: tag
    type: string
    required: false
    default: "latest"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-temporal"
    description: Name for the created container
  - name: ui_port
    type: int
    required: false
    default: "8233"
    description: Host port for the Temporal Web UI
---

You are starting a local the Temporal dev server instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:7233 -p {{.ui_port}}:8233 temporalio/temporal:{{.tag}} server start-dev --ip 0.0.0.0`

5. Wait for the service to come up (retry for up to ~30 seconds): `docker exec {{.container_name}} temporal operator cluster health --address localhost:7233`.
6. Report how to connect: point a worker or the CLI at `localhost:{{.port}}` and open the Web UI at http://localhost:{{.ui_port}}. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

The dev server keeps all history in memory. Also check the UI port is free in step 3.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
