---
name: setup-opensearch
version: 1.0.0
description: Run a single-node OpenSearch instance in Docker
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
    default: "9201"
    description: Host port to publish OpenSearch on
  - name: tag
    type: string
    required: false
    default: "2"
    description: Image tag of `opensearchproject/opensearch` to run
  - name: container_name
    type: string
    required: false
    default: "clawx-opensearch"
    description: Name for the created container
---

You are starting a local OpenSearch instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:9200 -e discovery.type=single-node -e DISABLE_SECURITY_PLUGIN=true opensearchproject/opensearch:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}` returns the cluster banner.
6. Report how to connect: `http://localhost:{{.port}}` (security plugin disabled — development only). Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
