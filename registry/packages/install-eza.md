---
name: install-eza
version: 1.0.0
description: Install eza, a modern replacement for ls
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - eza
params: []
---

You are installing eza on the user's machine. Use the bash tool.

1. Check whether eza is already installed by running `eza --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install eza`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y eza`.
   - Fedora/RHEL: `sudo dnf install -y eza`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `eza`, follow the install instructions at https://github.com/eza-community/eza/blob/main/INSTALL.md.
4. Run `eza --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
