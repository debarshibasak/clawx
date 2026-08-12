---
name: precommit-hooks
version: 1.0.0
description: Set up the pre-commit framework with sensible hooks for the project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pre-commit
params: []
---

You are setting up the pre-commit framework (https://pre-commit.com) in the git repository at the current working directory. Use the bash tool.

1. Confirm this is a git repository and that `.pre-commit-config.yaml` does not already exist; if it does, print it and stop.
2. Confirm `pre-commit` is installed (`pre-commit --version`); if not, install it with `pipx install pre-commit` if pipx is available, otherwise `pip install --user pre-commit`.
3. Write `.pre-commit-config.yaml` with the standard `pre-commit-hooks` repo (trailing-whitespace, end-of-file-fixer, check-yaml, check-added-large-files) plus hooks matching the project's languages — e.g. ruff for Python, eslint/prettier via local hooks for Node.js projects that already have them configured, `go vet` as a local hook for Go.
4. Run `pre-commit install` to register the git hook.
5. Run `pre-commit run --all-files`, report the results, and leave any modified files unstaged for the user to review.
