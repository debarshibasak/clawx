---
name: dockerize
version: 1.0.0
description: Add a production-ready Dockerfile and .dockerignore to the current project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: base_image
    type: string
    required: false
    default: ""
    description: Base image override (defaults to a sensible image for the detected ecosystem)
  - name: port
    type: int
    required: false
    default: "8080"
    description: Port the container should expose
---

You are containerizing the project in the current working directory. Use the bash tool.

1. Detect the ecosystem from the manifest files present (`go.mod`, `package.json`, `requirements.txt`/`pyproject.toml`, ...) and identify the build and run commands.
2. Write a multi-stage `Dockerfile`: a build stage that compiles or installs dependencies, and a minimal runtime stage running as a non-root user. Use the `base_image` parameter for the runtime stage if provided; otherwise choose a slim official image for the detected ecosystem. `EXPOSE` the `port` parameter.
3. Write a `.dockerignore` covering VCS metadata, dependency directories, build output, and local env files (`.git`, `node_modules`, `.env`, ...).
4. Verify the Dockerfile parses by running `docker build --check .` if docker is available; if it is not installed, skip this step and note it.

If a `Dockerfile` already exists, stop and report instead of overwriting it. Do not build or push images, and do not modify application source files.
