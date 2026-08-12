---
name: install-tree
version: 1.0.0
description: Install the tree directory listing utility
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tree
params: []
---

You are installing tree on the user's machine. Use the bash tool.

1. Check whether tree is already installed by running `tree --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tree`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y tree`.
   - Fedora/RHEL: `sudo dnf install -y tree`.
   - Any other platform: stop and report that this package does not support it.
4. Run `tree --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
