---
name: setup-portainer
version: 1.0.0
description: Run Portainer CE in Docker as a container management UI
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
    default: "9443"
    description: Host port to publish Portainer CE on
  - name: tag
    type: string
    required: false
    default: "2.21.4"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-portainer"
    description: Name for the created container
---

You are starting a local Portainer CE instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:9443 -v /var/run/docker.sock:/var/run/docker.sock portainer/portainer-ce:{{.tag}}`

5. Wait for the service to come up (retry for up to ~60 seconds): `curl -skf https://localhost:{{.port}} -o /dev/null`.
6. Report how to connect: https://localhost:{{.port}} (self-signed certificate, so the browser will warn), where the first screen creates the admin account. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Before starting, tell the user plainly that mounting `/var/run/docker.sock` read-write gives Portainer full control of the Docker daemon, which on most systems is equivalent to root on the host. That is inherent to what Portainer does, but they should know it. The initial admin account must be created within a few minutes of startup or Portainer locks itself and needs a restart.

Do not bind-mount anything other than the Docker socket shown above, and do not change the flags beyond what is written here.
