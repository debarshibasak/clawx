---
name: install-fd
version: 1.0.0
description: Install fd, a fast and user-friendly alternative to find
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - fd
params: []
---

You are installing fd on the user's machine. Use the bash tool.

1. Check whether fd is already installed by running `fd --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install fd`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y fd-find`.
   - Fedora/RHEL: `sudo dnf install -y fd-find`.
   - Any other platform: stop and report that this package does not support it.

   Note: on Debian/Ubuntu the binary is installed as `fdfind`; tell the user this instead of aliasing it yourself.
4. Run `fd --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
