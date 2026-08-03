---
name: setup-postgres
version: 1.0.0
description: Run a local PostgreSQL server in Docker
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
    default: "5432"
    description: Host port to publish PostgreSQL on
  - name: tag
    type: string
    required: false
    default: "16"
    description: Image tag of `postgres` to run
  - name: container_name
    type: string
    required: false
    default: "clawx-postgres"
    description: Name for the created container
---

You are starting a local PostgreSQL instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:5432 -e POSTGRES_PASSWORD=postgres postgres:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `docker exec {{.container_name}} pg_isready -U postgres`.
6. Report how to connect: `psql -h localhost -p {{.port}} -U postgres` with password `postgres`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
