---
name: devcontainer-gen
version: 1.0.0
description: Add a Dev Container configuration matching the project's real toolchain
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a Dev Container configuration to the project at the current working directory. Use the bash tool.

1. If `.devcontainer/` already exists, report its contents and stop.
2. Establish what the environment actually needs: language runtimes and versions (from `go.mod`, `.nvmrc`, `pyproject.toml`, `rust-toolchain.toml`), system packages the build requires, and the local services the project expects (database, cache, queue — check compose files and tests).
3. Write `.devcontainer/devcontainer.json` using an official image or `mcr.microsoft.com/devcontainers/<lang>` base, with:
   - `features` for the extra tooling the project uses (docker-in-docker, kubectl, terraform) rather than hand-rolled install scripts;
   - `forwardPorts` for the ports the app and its services listen on;
   - `postCreateCommand` running the project's real dependency install step;
   - `customizations.vscode.extensions` for the language's standard extensions;
   - `remoteUser` set to a non-root user.
4. If the project needs backing services, add a `docker-compose.yml` under `.devcontainer/` and reference it with `dockerComposeFile`/`service` instead of stuffing everything into one image.
5. Validate the JSON parses and, if the `devcontainer` CLI is available, run `devcontainer build` to confirm the image resolves.

Do not put secrets in `devcontainer.json` — use `containerEnv` referencing host variables and say which the user must set. Do not commit.
