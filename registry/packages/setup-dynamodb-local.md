---
name: setup-dynamodb-local
version: 1.0.0
description: Run Amazon DynamoDB Local in Docker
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
    default: "8000"
    description: Host port to publish DynamoDB Local on
  - name: tag
    type: string
    required: false
    default: "latest"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-dynamodb-local"
    description: Name for the created container
---

You are starting a local DynamoDB Local instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:8000 amazon/dynamodb-local:{{.tag}}`

5. Wait for the service to come up (retry for up to ~30 seconds): `curl -s -o /dev/null -w '%{http_code}' http://localhost:{{.port}}` — any HTTP response (including 400) means it is listening.
6. Report how to connect: `aws dynamodb list-tables --endpoint-url http://localhost:{{.port}}` with any dummy credentials, or point an SDK client at the same endpoint. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

DynamoDB Local accepts any credentials but the AWS SDKs still require some to be set; suggest dummy values such as `AWS_ACCESS_KEY_ID=local AWS_SECRET_ACCESS_KEY=local AWS_REGION=us-east-1`.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
