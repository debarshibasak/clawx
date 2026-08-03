---
name: setup-docker-registry
version: 1.0.0
description: Run a local Docker image registry in Docker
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
    default: "5000"
    description: Host port to publish the Docker Registry on
  - name: tag
    type: string
    required: false
    default: "2"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-docker-registry"
    description: Name for the created container
---

You are starting a local the Docker Registry instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:5000 registry:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}/v2/ -o /dev/null`.
6. Report how to connect: tag and push with `docker tag <image> localhost:{{.port}}/<image> && docker push localhost:{{.port}}/<image>`; list contents at `http://localhost:{{.port}}/v2/_catalog`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

This registry has no authentication and serves plain HTTP, which Docker only accepts for `localhost`. On macOS port 5000 is often taken by AirPlay Receiver — if step 3 finds it busy, suggest 5001.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
