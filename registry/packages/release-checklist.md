---
name: release-checklist
version: 1.0.0
description: Run a pre-release checklist and prepare the repository for tagging a version
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - changelog-gen
  - install-git
params:
  - name: version
    type: string
    required: true
    description: The semantic version being released, e.g. 1.4.0
---

You are preparing the repository in the current working directory for a release. A `CHANGELOG.md` exists (installed by the `changelog-gen` package). Use the bash tool.

Work through this checklist, reporting pass/fail for each item:

1. The working tree is clean (`git status --porcelain` is empty) and the current branch is the default branch.
2. The `version` parameter is valid semver and no tag `v<version>` already exists.
3. The test suite passes — detect and run the project's test command (`go test ./...`, `npm test`, `pytest`, ...). If no test command can be found, mark the item as skipped.
4. `CHANGELOG.md` has entries in its Unreleased section. Rename that section to `## [<version>] - <today's date>` and start a fresh empty `## [Unreleased]` above it.
5. Any version string in the project manifest (`package.json` "version", `pyproject.toml`, ...) is updated to the `version` parameter.

Finish by printing the exact commands the user should run to commit, tag `v<version>`, and push — but do not run them yourself. If any checklist item fails, stop at that item and explain what must be fixed.
