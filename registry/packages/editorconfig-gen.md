---
name: editorconfig-gen
version: 1.0.0
description: Generate an .editorconfig matching the project's existing code style
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding an `.editorconfig` to the project in the current working directory. Use the bash tool.

1. If `.editorconfig` already exists, print it and stop.
2. Sample a handful of source files across the languages present and detect the dominant style: indent character and width, and final-newline usage.
3. Write an `.editorconfig` with `root = true`, a `[*]` section matching the detected defaults (charset utf-8, trim trailing whitespace, insert final newline), and per-extension overrides only where a language genuinely differs (e.g. tabs in Go and Makefiles, 2-space YAML).
4. Print the generated file and a one-line justification per section.

Do not reformat any existing files.
