---
name: justfile-gen
version: 1.0.0
description: Generate a justfile with common task recipes for the project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a `justfile` (https://github.com/casey/just) to the project in the current working directory. Use the bash tool.

1. If a `justfile` or `Justfile` already exists, print it and stop.
2. Detect the ecosystem from manifest files and identify the real build, test, lint, format, and run commands for this specific project (read the manifest scripts/targets — do not guess generic ones).
3. Write a `justfile` with a `default` recipe that lists available recipes, plus `build`, `test`, `lint`, and `run` recipes wired to the detected commands. Only include recipes whose commands actually exist for this project.
4. If `just` is installed, run `just --list` to validate the file parses; otherwise note that validation was skipped and how to install just.
5. Print the file and summarize what each recipe runs.
