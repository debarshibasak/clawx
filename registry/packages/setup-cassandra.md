---
name: setup-cassandra
version: 1.0.0
description: Run a local Apache Cassandra node in Docker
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
    default: "9042"
    description: Host port to publish Apache Cassandra on
  - name: tag
    type: string
    required: false
    default: "5.0"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-cassandra"
    description: Name for the created container
---

You are starting a local Apache Cassandra instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:9042 cassandra:{{.tag}}`

5. Wait for the service to come up (retry for up to ~120 seconds): `docker exec {{.container_name}} cqlsh -e "describe keyspaces"`.
6. Report how to connect: `cqlsh localhost {{.port}}` (no authentication in the default single-node configuration). Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Cassandra takes well over a minute to become queryable on first boot and wants at least 2 GB of memory; say so rather than declaring failure early.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
