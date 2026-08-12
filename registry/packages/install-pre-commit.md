---
name: install-pre-commit
version: 1.0.0
description: Install the pre-commit git hook framework
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - pre-commit
params: []
---

You are installing pre-commit, a framework for managing git hooks on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `pre-commit --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install pre-commit` (or `brew install pre-commit`).
   - Linux: `pipx install pre-commit`.
   - Any other platform: stop and report that this package does not support it.
4. Run `pre-commit --version` again to confirm the installation succeeded and report the installed version.

Do not run `pre-commit install` in any repository and do not create a `.pre-commit-config.yaml` — the `precommit-hooks` package does that.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
