---
name: install-dagger
version: 1.0.0
description: Install the Dagger CI pipeline engine CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-docker
provides:
  - dagger
params: []
---

You are installing the Dagger CLI for portable CI pipelines on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `dagger version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install dagger/tap/dagger`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `curl -fsSL https://dl.dagger.io/dagger/install.sh | BIN_DIR=/usr/local/bin sudo -E sh` (the official installer). Show the user the command before running it.
   - Any other platform: stop and report that this package does not support it.
4. Run `dagger version` again to confirm the installation succeeded and report the installed version.

Dagger executes pipelines in containers, so a working Docker daemon is required. Do not run any pipeline.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
