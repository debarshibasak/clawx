---
name: setup-sonarqube
version: 1.0.0
description: Run a local SonarQube Community code quality server in Docker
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
    description: Host port to publish SonarQube Community Edition on
  - name: tag
    type: string
    required: false
    default: "community"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-sonarqube"
    description: Name for the created container
---

You are starting a local SonarQube Community Edition instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:9000 sonarqube:{{.tag}}`

5. Wait for the service to come up (retry for up to ~180 seconds): `curl -sf http://localhost:{{.port}}/api/system/status` until it reports `"status":"UP"`.
6. Report how to connect: http://localhost:{{.port}} with the default credentials `admin` / `admin`, which it will force you to change on first login. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

SonarQube wants at least 2 GB of memory and, on Linux, `vm.max_map_count >= 524288`. Check `sysctl vm.max_map_count` on Linux and, if it is too low, report the `sudo sysctl -w vm.max_map_count=524288` command rather than running it yourself. Startup regularly takes two minutes.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
