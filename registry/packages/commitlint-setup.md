---
name: commitlint-setup
version: 1.0.0
description: Enforce Conventional Commits with commitlint and a commit-msg hook
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are setting up commitlint in the Node.js project at the current working directory. Use the bash tool.

1. Confirm `package.json` exists and this is a git repository; otherwise stop and report why.
2. If commitlint is already configured (`commitlint.config.*` or a `commitlint` key in `package.json`), report what exists and stop.
3. Install dev dependencies `@commitlint/cli` and `@commitlint/config-conventional` using the package manager detected from lockfiles.
4. Write `commitlint.config.mjs` extending `@commitlint/config-conventional`.
5. Wire the `commit-msg` hook: if husky is already set up, add a husky hook; otherwise write a plain executable `.git/hooks/commit-msg` that runs `npx --no -- commitlint --edit "$1"`.
6. Validate the setup by piping a sample good and bad message through `npx commitlint` and show both results.
