---
name: rest-api-scaffold
version: 1.0.0
description: Scaffold a REST API service with health checks, config, and tests
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: framework
    type: string
    required: false
    default: ""
    description: Framework to use (e.g. fastapi, express, chi, axum); empty means infer from the project
---

You are scaffolding a REST API service in the project at the current working directory. Use the bash tool.

1. Detect the ecosystem (or use the `framework` parameter) and confirm the project is empty enough to scaffold into; if an HTTP server already exists, report it and stop.
2. Build the service skeleton with the parts every real service needs: routing with a versioned prefix (`/api/v1`), `/healthz` and `/readyz` endpoints, configuration from environment variables with validation at startup, structured JSON logging with a request ID, graceful shutdown on SIGTERM, request timeouts, and a consistent JSON error shape.
3. Add one real resource with the full CRUD set, backed by an in-memory store behind an interface, so swapping in a database is a one-file change.
4. Write tests for the handlers — success, validation failure, and not-found — using the framework's test client rather than a live socket.
5. Run the tests and start the server briefly to confirm `/healthz` responds, then shut it down.

Do not add authentication scaffolding that looks real but is not enforced — either wire it properly or leave it out and say so. Do not commit.
