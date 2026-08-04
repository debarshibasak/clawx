---
name: setup-github-actions
version: 1.0.0
description: Detect the ecosystem and add a GitHub Actions CI workflow that runs this repository's real build, test, and lint commands
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: workflow_name
    type: string
    required: false
    default: ci.yml
    description: Filename to create under .github/workflows/
---

You are adding a GitHub Actions CI workflow to the repository in the current working directory. Use the bash tool.

1. Inventory `.github/workflows/`. If a workflow already builds or tests this project, print its path and stop — do not create a competing one.
2. Detect the ecosystem(s) from manifests (`go.mod`, `package.json`, `pyproject.toml`/`requirements.txt`, `Cargo.toml`, `pom.xml`/`build.gradle`, ...). A repo can have more than one; cover each with its own job.
3. Work out the real commands: prefer `Makefile`/`justfile` targets and `package.json` scripts over generic defaults, and read toolchain versions from the manifests (`go` directive, `engines`, `requires-python`, ...).
4. Write `.github/workflows/<workflow_name>` triggered on `push` to the default branch and on `pull_request`: checkout, ecosystem setup action with dependency caching, then the build, test, and (if configured in the repo) lint commands. Pin action versions to major tags.
5. Run the same commands locally right now and report each result, so the user knows whether the first CI run will be green.

Do not enable extra features nobody asked for (releases, publishing, matrix builds across OSes), do not modify existing workflows, and do not commit — leave the file for review.
