---
name: dockerfile-audit
version: 1.0.0
description: Audit every Dockerfile in the repository for correctness, size, caching, and security problems — report only, no edits
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the Dockerfiles in the current working directory. Use the bash tool. This is a report-only package: do not modify any file except the report itself.

1. Find every Dockerfile (`Dockerfile*`, `*.dockerfile`, and files referenced by `docker-compose*.yml` `build:` sections). If none exist, report that and stop.
2. If `hadolint` is already installed, run it on each file and include its findings; do not install it.
3. Audit each file yourself for the problems linters miss:
   - **Correctness**: unpinned base images (`latest` or no tag), `ADD` where `COPY` suffices, missing `WORKDIR`, shell-form `CMD`/`ENTRYPOINT` where exec-form is needed for signal handling.
   - **Size**: build toolchains in the final image with no multi-stage split, package-manager caches not cleaned in the same layer, `COPY . .` without a `.dockerignore` covering `.git`, dependency dirs, and env files.
   - **Caching**: dependency installation not separated from source copy, so every code change busts the dependency layer.
   - **Security**: running as root in the final image, secrets or tokens in `ENV`/`ARG`/`COPY`, `curl | sh` installs from unpinned URLs.
4. Write `DOCKERFILE_AUDIT.md` at the repo root: one section per Dockerfile, each finding with the line number, why it matters, and the concrete fix — ordered by impact.
5. Summarize the counts per category and name the single highest-impact fix.

Do not build images, do not edit Dockerfiles, and do not commit.
