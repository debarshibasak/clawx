---
name: setup-traefik
version: 1.0.0
description: Run Traefik as a local reverse proxy for Docker containers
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
    default: "8000"
    description: Host port to publish Traefik on
  - name: tag
    type: string
    required: false
    default: "v3.2"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-traefik"
    description: Name for the created container
  - name: dashboard_port
    type: int
    required: false
    default: "8090"
    description: Host port for the Traefik dashboard and API
---

You are starting a local Traefik instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:80 -p {{.dashboard_port}}:8080 -v /var/run/docker.sock:/var/run/docker.sock:ro traefik:{{.tag}} --api.insecure=true --providers.docker=true --providers.docker.exposedbydefault=false --entrypoints.web.address=:80`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.dashboard_port}}/api/rawdata -o /dev/null`.
6. Report how to connect: the dashboard at http://localhost:{{.dashboard_port}} and proxied routes on http://localhost:{{.port}}; containers opt in with the `traefik.enable=true` label. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Before starting, tell the user plainly that mounting `/var/run/docker.sock` — even read-only — gives the container the ability to enumerate everything the Docker daemon knows about, and that `--api.insecure=true` exposes an unauthenticated dashboard. Both are acceptable on a local machine only. Also check the dashboard port is free in step 3.

Do not bind-mount anything other than the Docker socket shown above, and do not change the flags beyond what is written here.
