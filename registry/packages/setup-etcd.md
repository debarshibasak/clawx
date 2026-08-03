---
name: setup-etcd
version: 1.0.0
description: Run a single-node etcd key-value store in Docker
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
    default: "2379"
    description: Host port to publish etcd on
  - name: tag
    type: string
    required: false
    default: "v3.5.16"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-etcd"
    description: Name for the created container
---

You are starting a local etcd instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:2379 quay.io/coreos/etcd:{{.tag}} /usr/local/bin/etcd --name node1 --listen-client-urls http://0.0.0.0:2379 --advertise-client-urls http://0.0.0.0:2379`

5. Wait for the service to come up (retry for up to ~30 seconds): `docker exec {{.container_name}} etcdctl --endpoints=http://localhost:2379 endpoint health`.
6. Report how to connect: `etcdctl --endpoints=http://localhost:{{.port}}` (no authentication is configured). Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
