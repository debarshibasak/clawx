---
name: contributing-gen
version: 1.0.0
description: Generate a CONTRIBUTING.md grounded in how the project actually builds and tests
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are writing `CONTRIBUTING.md` for the project at the current working directory. Use the bash tool.

1. If `CONTRIBUTING.md` or `.github/CONTRIBUTING.md` already exists, print it and stop.
2. Establish the facts before writing: the build, test, lint, and formatting commands (from `Makefile`, `justfile`, `package.json` scripts, or CI workflows), the language toolchain versions required, the branch naming and commit conventions visible in `git log`, and whether hooks (`.pre-commit-config.yaml`, `lefthook.yml`) are configured.
3. Write `CONTRIBUTING.md` covering: prerequisites, getting the project running locally, the exact commands to build/test/lint, how to structure a change, the commit message convention, how to open a pull request, and where to ask questions.
4. Run every command you documented and confirm it works; correct anything that does not, and note steps you could not verify.

Every command in the file must be one you actually ran. Do not commit the file.
