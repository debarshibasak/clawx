---
name: ci-baseline
version: 1.0.0
description: Set up CI, a linter, and pre-commit hooks for the detected ecosystem, configured against how this repository actually builds
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: hook_manager
    type: string
    required: false
    default: pre-commit
    description: Git-hook manager to configure (pre-commit or lefthook)
---

You are setting up a CI/lint/hooks baseline for the repository in the current working directory. Use the bash tool.

**Understand the repo before writing anything.**

1. Detect the ecosystem from manifests (`go.mod`, `package.json`, `pyproject.toml`/`requirements.txt`, `Cargo.toml`, ...) and work out the real build and test commands — from the manifest's scripts, a `Makefile`, or the conventional commands for the ecosystem. Run the test command once so you know whether the baseline starts green.
2. Inventory what already exists: workflows under `.github/workflows/`, linter configs (`.golangci.yml`, `eslint.config.*`, `ruff` config in `pyproject.toml`, ...), and hook configs (`.pre-commit-config.yaml`, `lefthook.yml`). Anything that exists is respected and reported, never overwritten.

**Add the three layers, skipping any that already exist.**

3. Linter: pick the standard one for the ecosystem (golangci-lint for Go, eslint + prettier for JS/TS, ruff for Python, clippy + rustfmt for Rust) and write a minimal config that enables the defaults plus formatting checks — no aggressive rule sets that bury the user in findings on day one.
4. CI: write `.github/workflows/ci.yml` triggered on `push` to the default branch and on `pull_request`, running the repo's actual build, test, and lint commands from step 1 with the ecosystem's setup action and dependency caching.
5. Hooks: configure the manager named by the `hook_manager` parameter with fast pre-commit checks only (format + lint on staged files); the full test suite belongs in CI, not in a hook. Install the hooks into `.git/hooks` only if the manager's CLI is already installed; otherwise write the config and report the install command.

**Prove it works.**

6. Run the linter once over the repo and report the finding count — do not fix findings, that is a separate decision.
7. Summarize: what was detected, what was created vs. already present, the lint finding count, and whether the first CI run will be green based on the local test run.

Never delete or rewrite existing configs, never auto-fix lint findings, and never commit — leave everything for review.
