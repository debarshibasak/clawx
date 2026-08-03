---
name: setup-keycloak
version: 1.0.0
description: Run Keycloak in development mode in Docker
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
    description: Host port to publish Keycloak on
  - name: tag
    type: string
    required: false
    default: "26.0"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-keycloak"
    description: Name for the created container
---

You are starting a local Keycloak instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:8080 -e KC_BOOTSTRAP_ADMIN_USERNAME=admin -e KC_BOOTSTRAP_ADMIN_PASSWORD=clawxdevpass quay.io/keycloak/keycloak:{{.tag}} start-dev`

5. Wait for the service to come up (retry for up to ~90 seconds): `curl -sf http://localhost:{{.port}}/realms/master -o /dev/null`.
6. Report how to connect: the admin console at http://localhost:{{.port}}/admin with user `admin` / password `clawxdevpass`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

On Keycloak releases before 26 the bootstrap variables are named `KEYCLOAK_ADMIN` and `KEYCLOAK_ADMIN_PASSWORD`; if the container exits complaining about the admin user, retry once with those names. `start-dev` uses an in-memory database and is never suitable for production.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
