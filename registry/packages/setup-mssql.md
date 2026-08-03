---
name: setup-mssql
version: 1.0.0
description: Run Microsoft SQL Server (Developer edition) in Docker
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
    default: "1433"
    description: Host port to publish SQL Server on
  - name: tag
    type: string
    required: false
    default: "2022-latest"
    description: Image tag to run
  - name: container_name
    type: string
    required: false
    default: "clawx-mssql"
    description: Name for the created container
  - name: sa_password
    type: string
    required: false
    default: "ClawxDev!2345"
    description: SA password (SQL Server requires 8+ chars with upper, lower, digit, and symbol)
---

You are starting a local SQL Server instance in Docker for development use. Use the bash tool.

1. Confirm Docker is usable by running `docker info`. If it fails, stop and report — this package depends on `install-docker`, so the daemon may simply not be running.
2. If a container named `{{.container_name}}` already exists (`docker ps -a`), report its status and stop. Never remove or restart an existing container.
3. Check that host port `{{.port}}` is free (`lsof -i :{{.port}}` or `nc -z localhost {{.port}}`); if it is taken, stop and report what is using it.
4. Start the container:

   `docker run -d --name {{.container_name}} -p {{.port}}:1433 -e ACCEPT_EULA=Y -e MSSQL_PID=Developer -e MSSQL_SA_PASSWORD={{.sa_password}} mcr.microsoft.com/mssql/server:{{.tag}}`

5. Wait for the service to come up (retry for up to ~60 seconds): `docker exec {{.container_name}} /opt/mssql-tools18/bin/sqlcmd -S localhost -U sa -P '{{.sa_password}}' -C -Q "SELECT 1"`.
6. Report how to connect: `sqlcmd -S localhost,{{.port}} -U sa -P '<sa_password>' -C`, or any client using `Server=localhost,{{.port}};User Id=sa`. Also mention that data lives inside the container and will be lost when it is removed, and that the container can be stopped with `docker stop {{.container_name}}`.

Setting `ACCEPT_EULA=Y` accepts the Microsoft SQL Server EULA and `MSSQL_PID=Developer` selects the Developer edition, which is free for development and testing but not licensed for production. State both facts in the report. Older image tags ship sqlcmd at `/opt/mssql-tools/bin/sqlcmd`; fall back to that path if the health check cannot find the binary.

Do not bind-mount host directories and do not change the credentials or flags beyond what is written above.
