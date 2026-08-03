---
name: setup-redpanda
version: 1.0.0
description: Run a single-node Redpanda (Kafka-compatible) broker in Docker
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
    default: "9092"
    description: Host port to publish Redpanda on
  - name: tag
    type: string
    required: false
    default: "latest"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-redpanda"
    description: Name for the created container
  - name: admin_port
    type: int
    required: false
    default: "9644"
    description: Host port for the Redpanda admin API
---

You are starting a local Redpanda instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:9092 -p {{.admin_port}}:9644 redpandadata/redpanda:{{.tag}} redpanda start --smp 1 --memory 1G --overprovisioned --node-id 0 --check=false --kafka-addr PLAINTEXT://0.0.0.0:9092 --advertise-kafka-addr PLAINTEXT://localhost:{{.port}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `docker exec {{.container_name}} rpk cluster info`.
6. Report how to connect: any Kafka client at `localhost:{{.port}}`, or `docker exec -it {{.container_name}} rpk topic create demo`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Also check the admin port is free in step 3. Redpanda speaks the Kafka protocol, so `kcat` and standard Kafka clients work unchanged.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
