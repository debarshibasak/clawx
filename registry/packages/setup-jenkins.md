---
name: setup-jenkins
version: 1.0.0
description: Run a local Jenkins LTS controller in Docker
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
    default: "8080"
    description: Host port to publish Jenkins on
  - name: tag
    type: string
    required: false
    default: "lts-jdk21"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-jenkins"
    description: Name for the created container
  - name: agent_port
    type: int
    required: false
    default: "50000"
    description: Host port for inbound Jenkins agents
---

You are starting a local Jenkins instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:8080 -p {{.agent_port}}:50000 jenkins/jenkins:{{.tag}}`

5. Wait for the service to come up (retry for up to ~90 seconds): `curl -sf http://localhost:{{.port}}/login -o /dev/null`.
   Read the one-time unlock password with `docker exec {{.container_name}} cat /var/jenkins_home/secrets/initialAdminPassword` and include it in the report.
6. Report how to connect: http://localhost:{{.port}}, unlocking it with the initial admin password printed above. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Also check the agent port is free in step 3. `JENKINS_HOME` lives inside the container, so jobs and plugins vanish with it.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
