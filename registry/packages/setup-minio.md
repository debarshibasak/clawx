---
name: setup-minio
version: 1.0.0
description: Run a local S3-compatible MinIO object store in Docker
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
    default: "9000"
    description: Host port to publish MinIO on
  - name: tag
    type: string
    required: false
    default: "latest"
    description: Image tag of `minio/minio` to run
  - name: container_name
    type: string
    required: false
    default: "clawx-minio"
    description: Name for the created container
---

You are starting a local MinIO instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:9000 minio/minio:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}/minio/health/live`.
6. Report how to connect: S3 API at `http://localhost:{{.port}}`, console on the port mapped from 9001 (add `-p 9001:9001`), credentials `minioadmin` / `minioadmin`. Append `server /data --console-address :9001` as the container command. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
