---
name: makefile-gen
version: 1.0.0
description: Generate a Makefile with standard targets for the detected project type
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are writing a Makefile for the project in the current working directory. Use the bash tool.

1. Detect the ecosystem and its real commands: how this specific project is built, tested, linted, and run. Read the manifest scripts (`package.json` "scripts", `pyproject.toml` tools, ...) rather than assuming defaults.
2. Write a `Makefile` with `.PHONY` targets: `build`, `test`, `lint`, `run`, `clean`, and `help` (the default goal, listing each target with a `##` comment description). Only include targets whose underlying command actually exists — omit `lint` if no linter is configured, and say so.
3. Verify with `make -n <target>` for each target that the recipes expand without error.

If a `Makefile` already exists, stop and report instead of overwriting it. Do not install any tools.
