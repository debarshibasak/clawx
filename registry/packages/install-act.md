---
name: install-act
version: 1.0.0
description: Install act to run GitHub Actions workflows locally
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-docker
provides:
  - act
params: []
---

You are installing act, a local runner for GitHub Actions workflows on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `act --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install act`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/nektos/act/releases/latest, verify it extracts cleanly, and install the `act` binary to `/usr/local/bin` with `sudo install -m 0755`.
   - Any other platform: stop and report that this package does not support it.
4. Run `act --version` again to confirm the installation succeeded and report the installed version.

act runs workflow jobs in containers, so Docker must be running. Do not execute any workflow as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
