---
name: install-direnv
version: 1.0.0
description: Install direnv, a per-directory environment variable manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - direnv
params: []
---

You are installing direnv on the user's machine. Use the bash tool.

1. Check whether direnv is already installed by running `direnv --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install direnv`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y direnv`.
   - Fedora/RHEL: `sudo dnf install -y direnv`.
   - Any other platform: stop and report that this package does not support it.

   After installing, tell the user which hook line to add to their shell rc (`direnv hook <shell>`), but do not edit their dotfiles.
4. Run `direnv --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
