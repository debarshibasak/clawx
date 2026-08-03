---
name: gitlab-ci-gen
version: 1.0.0
description: Generate a .gitlab-ci.yml pipeline for the current project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a GitLab CI pipeline to the project at the current working directory. Use the bash tool.

1. If `.gitlab-ci.yml` already exists, report its stages and stop — do not overwrite it.
2. Detect the ecosystem from the manifest files present and identify the real build, lint, and test commands (read the `Makefile`, `package.json` scripts, or `justfile` if present rather than guessing).
3. Write `.gitlab-ci.yml` with `build`, `test`, and `lint` stages, a suitable official image, a `cache:` entry keyed on the lockfile for the dependency directory, and `rules:` so the pipeline runs on merge requests and on the default branch.
4. Add a commented-out `container_build` job showing how to build and push to the GitLab container registry with `$CI_REGISTRY_IMAGE`, so the user can enable it deliberately.
5. Run the build, lint, and test commands locally and report their results.

Reference credentials only through GitLab CI variables such as `$CI_REGISTRY_PASSWORD` — never inline a secret. Do not commit the file.
