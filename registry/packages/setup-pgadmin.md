---
name: setup-pgadmin
version: 1.0.0
description: Run pgAdmin 4 in Docker as a web UI for PostgreSQL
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
    default: "5050"
    description: Host port to publish pgAdmin 4 on
  - name: tag
    type: string
    required: false
    default: "latest"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-pgadmin"
    description: Name for the created container
  - name: email
    type: string
    required: false
    default: "admin@example.com"
    description: Login email for the pgAdmin account
---

You are starting a local pgAdmin 4 instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:80 -e PGADMIN_DEFAULT_EMAIL={{.email}} -e PGADMIN_DEFAULT_PASSWORD=clawxdevpass dpage/pgadmin4:{{.tag}}`

5. Wait for the service to come up (retry for up to ~60 seconds): `curl -sf http://localhost:{{.port}}/misc/ping`.
6. Report how to connect: http://localhost:{{.port}}, signing in with the `email` parameter and password `clawxdevpass`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

To reach a PostgreSQL container started by `setup-postgres`, pgAdmin must use that container's name or `host.docker.internal` — `localhost` inside the pgAdmin container is pgAdmin itself. Mention this when reporting.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
