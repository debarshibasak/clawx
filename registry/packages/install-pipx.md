---
name: install-pipx
version: 1.0.0
description: Install pipx for running Python applications in isolated environments
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - pipx
params: []
---

You are installing pipx on the user's machine. Use the bash tool.

1. Check whether pipx is already installed by running `pipx --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install pipx`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y pipx`.
   - Fedora/RHEL: `sudo dnf install -y pipx`.
   - Any other platform: stop and report that this package does not support it.

   After installing, run `pipx ensurepath` and relay any PATH guidance it prints; do not edit shell profiles yourself.
4. Run `pipx --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
