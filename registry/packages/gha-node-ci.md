---
name: gha-node-ci
version: 1.0.0
description: Add a GitHub Actions CI workflow for a Node.js project (install, lint, test)
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a GitHub Actions CI workflow to the Node.js project at the current working directory. Use the bash tool.

1. Confirm `package.json` exists; if not, stop and report that this is not a Node.js project. If `.github/workflows/` already contains a workflow that tests the project, report it and stop.
2. Detect the package manager from lockfiles and which scripts exist (`lint`, `test`, `build`).
3. Write `.github/workflows/ci.yml` triggered on `push` to the default branch and on `pull_request`: check out, set up Node via `actions/setup-node` (LTS, with package-manager caching), install with the lockfile-respecting command (`npm ci`, `pnpm install --frozen-lockfile`, ...), then run each script that exists.
4. Run the same install and scripts locally and report the results.

Do not commit the workflow; leave it for review.
