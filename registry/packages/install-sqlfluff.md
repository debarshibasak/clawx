---
name: install-sqlfluff
version: 1.0.0
description: Install the SQLFluff SQL linter and formatter
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - sqlfluff
params: []
---

You are installing SQLFluff, a dialect-aware SQL linter and formatter on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `sqlfluff --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install sqlfluff`.
   - Linux: `pipx install sqlfluff`.
   - Any other platform: stop and report that this package does not support it.
4. Run `sqlfluff --version` again to confirm the installation succeeded and report the installed version.

Do not lint or reformat any SQL as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
