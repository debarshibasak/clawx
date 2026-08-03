---
name: dependabot-config
version: 1.0.0
description: Add a GitHub Dependabot configuration covering the project's ecosystems
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a Dependabot configuration to the repository at the current working directory. Use the bash tool.

1. If `.github/dependabot.yml` already exists, print it and stop.
2. Detect the ecosystems present: manifests (`go.mod`, `package.json`, `requirements.txt`/`pyproject.toml`, `Cargo.toml`, `Gemfile`, `pom.xml`, ...), a `Dockerfile`, and workflow files under `.github/workflows/`.
3. Write `.github/dependabot.yml` (version 2) with one `updates` entry per detected ecosystem, each on a weekly schedule, including `github-actions` if workflows exist and `docker` if a Dockerfile exists.
4. Print the generated file and list which ecosystems were detected and which were skipped.

Do not commit the file; leave it for the user to review.
