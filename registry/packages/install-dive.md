---
name: install-dive
version: 1.0.0
description: Install dive for exploring Docker image layers
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - dive
params: []
---

You are installing dive on the user's machine. Use the bash tool.

1. Check whether dive is already installed by running `dive --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install dive`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y dive`.
   - Fedora/RHEL: `sudo dnf install -y dive`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `dive`, download the latest release from https://github.com/wagoodman/dive/releases into `/usr/local/bin` instead.
4. Run `dive --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
