---
name: install-buf
version: 1.0.0
description: Install buf for linting and building Protocol Buffers
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - buf
params: []
---

You are installing Buf on the user's machine. Use the bash tool.

1. Check whether Buf is already installed by running `buf --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install buf`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y buf`.
   - Fedora/RHEL: `sudo dnf install -y buf`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `buf`, download the latest release from https://github.com/bufbuild/buf/releases into `/usr/local/bin` instead.
4. Run `buf --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
