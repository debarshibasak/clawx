---
name: install-black
version: 1.0.0
description: Install the black Python formatter
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - black
params: []
---

You are installing black, the opinionated Python code formatter on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `black --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install black` (or `brew install black`).
   - Linux: `pipx install black`.
   - Any other platform: stop and report that this package does not support it.
4. Run `black --version` again to confirm the installation succeeded and report the installed version.

Install black globally with pipx rather than into a project virtualenv, and do not format any files as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
