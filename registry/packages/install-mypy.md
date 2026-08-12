---
name: install-mypy
version: 1.0.0
description: Install the mypy Python type checker
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - mypy
params: []
---

You are installing mypy, the static type checker for Python on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `mypy --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install mypy` (or `brew install mypy`).
   - Linux: `pipx install mypy`.
   - Any other platform: stop and report that this package does not support it.
4. Run `mypy --version` again to confirm the installation succeeded and report the installed version.

Do not type-check any project as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
