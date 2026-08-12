---
name: install-markdownlint
version: 1.0.0
description: Install markdownlint-cli2 for linting Markdown files
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - markdownlint-cli2
params: []
---

You are installing markdownlint-cli2, a Markdown style checker on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `markdownlint-cli2 --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g markdownlint-cli2`.
   - Linux: `npm install -g markdownlint-cli2`.
   - Any other platform: stop and report that this package does not support it.
4. Run `markdownlint-cli2 --version` again to confirm the installation succeeded and report the installed version.

Do not lint or rewrite any file as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
