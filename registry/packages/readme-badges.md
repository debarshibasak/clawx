---
name: readme-badges
version: 1.0.0
description: Add accurate status badges to the README
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are adding badges to the README of the repository at the current working directory. Use the bash tool with read-only commands.

1. Determine the repository host, owner, and name from `git remote get-url origin`. If there is no remote, stop and report.
2. Establish which badges are true: a CI badge only for a workflow that exists (use its real filename), a license badge matching the actual `LICENSE`, a language/version badge from `go.mod`, `package.json` engines, or `pyproject.toml`, a release badge only if tags exist, and a coverage badge only if the project already publishes coverage.
3. Insert the badge line immediately under the README's title, keeping the existing style. Do not add a badge for something the project does not have — a broken or misleading badge is worse than none.
4. List each badge you added with the fact that justifies it, and each badge you deliberately skipped with the reason.

Modify only the README, and do not commit.
