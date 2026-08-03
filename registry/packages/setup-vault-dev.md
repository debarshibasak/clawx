---
name: setup-vault-dev
version: 1.0.0
description: Run HashiCorp Vault in dev mode in Docker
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
    default: "8200"
    description: Host port to publish HashiCorp Vault (dev mode) on
  - name: tag
    type: string
    required: false
    default: "1.18"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-vault-dev"
    description: Name for the created container
---

You are starting a local HashiCorp Vault (dev mode) instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} --cap-add=IPC_LOCK -p {{.port}}:8200 -e VAULT_DEV_ROOT_TOKEN_ID=root -e VAULT_DEV_LISTEN_ADDRESS=0.0.0.0:8200 hashicorp/vault:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -sf http://localhost:{{.port}}/v1/sys/health`.
6. Report how to connect: `export VAULT_ADDR=http://localhost:{{.port}}` and `export VAULT_TOKEN=root`, or the UI at http://localhost:{{.port}}. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Dev mode keeps everything in memory, starts unsealed, and uses a fixed root token. State it plainly: this is for local development only and must never hold a real secret.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
