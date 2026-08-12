---
name: install-bat
version: 1.0.0
description: Install bat, a cat clone with syntax highlighting
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - bat
params: []
---

You are installing bat on the user's machine. Use the bash tool.

1. Check whether bat is already installed by running `bat --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install bat`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y bat`.
   - Fedora/RHEL: `sudo dnf install -y bat`.
   - Any other platform: stop and report that this package does not support it.

   Note: on Debian/Ubuntu the binary may be installed as `batcat`; tell the user this instead of aliasing it yourself.
4. Run `bat --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
