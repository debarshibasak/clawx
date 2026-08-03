---
name: setup-influxdb
version: 1.0.0
description: Run a local InfluxDB 2 time-series database in Docker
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
    default: "8086"
    description: Host port to publish InfluxDB on
  - name: tag
    type: string
    required: false
    default: "2.7"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-influxdb"
    description: Name for the created container
---

You are starting a local InfluxDB instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:8086 -e DOCKER_INFLUXDB_INIT_MODE=setup -e DOCKER_INFLUXDB_INIT_USERNAME=admin -e DOCKER_INFLUXDB_INIT_PASSWORD=clawxdevpass -e DOCKER_INFLUXDB_INIT_ORG=clawx -e DOCKER_INFLUXDB_INIT_BUCKET=dev influxdb:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}/health`.
6. Report how to connect: the UI at http://localhost:{{.port}} with user `admin` / password `clawxdevpass`, organization `clawx`, bucket `dev`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
