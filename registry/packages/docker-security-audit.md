---
name: docker-security-audit
version: 1.0.0
description: Audit the project's Dockerfiles and images for security problems
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-trivy
params: []
---

You are auditing the container setup of the project at the current working directory. Use the bash tool.

1. Read every `Dockerfile` and audit it for: running as root, unpinned base image tags (`latest`) or unpinned package installs, secrets passed via `ARG`/`ENV` or copied in, `ADD` from a URL, `curl | sh` installs, missing `HEALTHCHECK`, a build context that copies the whole repo including `.git`, and a single-stage build that ships the toolchain.
2. Run `hadolint` on each Dockerfile if available, and reconcile its findings with yours.
3. If an image has been built, scan it with `trivy image <name>` and report the fixable OS and library vulnerabilities separately from the unfixable ones.
4. Check `.dockerignore` covers `.git`, `.env`, credentials, and dependency directories — its absence is a common source of leaked secrets in image layers.
5. Report findings ordered by severity, each with the file, line, why it matters, and the concrete fix.

Report only — do not edit the Dockerfile, build, or push anything.
