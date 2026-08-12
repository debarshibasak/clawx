---
name: install-zoxide
version: 1.0.0
description: Install zoxide, a smarter cd command
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - zoxide
params: []
---

You are installing zoxide on the user's machine. Use the bash tool.

1. Check whether zoxide is already installed by running `zoxide --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install zoxide`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y zoxide`.
   - Fedora/RHEL: `sudo dnf install -y zoxide`.
   - Any other platform: stop and report that this package does not support it.

   After installing, tell the user which init line their shell rc needs (`zoxide init <shell>`), but do not edit their dotfiles.
4. Run `zoxide --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
