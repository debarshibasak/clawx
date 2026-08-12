---
name: install-ripgrep
version: 1.0.0
description: Install ripgrep, a fast recursive line-oriented search tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - rg
params: []
---

You are installing ripgrep on the user's machine. Use the bash tool.

1. Check whether ripgrep is already installed by running `rg --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install ripgrep`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y ripgrep`.
   - Fedora/RHEL: `sudo dnf install -y ripgrep`.
   - Any other platform: stop and report that this package does not support it.
4. Run `rg --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
