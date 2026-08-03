---
name: setup-neo4j
version: 1.0.0
description: Run a local Neo4j graph database in Docker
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
    default: "7474"
    description: Host port to publish Neo4j on
  - name: tag
    type: string
    required: false
    default: "5"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-neo4j"
    description: Name for the created container
  - name: bolt_port
    type: int
    required: false
    default: "7687"
    description: Host port to publish the Bolt protocol on
  - name: password
    type: string
    required: false
    default: "clawxdevpass"
    description: Password for the neo4j user (Neo4j requires at least 8 characters)
---

You are starting a local Neo4j instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:7474 -p {{.bolt_port}}:7687 -e NEO4J_AUTH=neo4j/{{.password}} neo4j:{{.tag}}`

5. Wait for the service to come up (retry for up to ~60 seconds): `docker exec {{.container_name}} cypher-shell -u neo4j -p {{.password}} "RETURN 1"`.
6. Report how to connect: the browser UI at http://localhost:{{.port}} and Bolt at `bolt://localhost:{{.bolt_port}}`, user `neo4j` with the `password` parameter. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Also check the Bolt port is free in step 3. These are development credentials — never reuse them anywhere real.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
