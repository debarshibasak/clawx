---
name: install-yamllint
version: 1.0.0
description: Install yamllint for checking YAML syntax and style
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - yamllint
params: []
---

You are installing yamllint, a linter for YAML files on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `yamllint --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install yamllint` (or `brew install yamllint`).
   - Linux: `pipx install yamllint`.
   - Any other platform: stop and report that this package does not support it.
4. Run `yamllint --version` again to confirm the installation succeeded and report the installed version.

Do not lint any file as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
