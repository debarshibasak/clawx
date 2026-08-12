---
name: install-btop
version: 1.0.0
description: Install the btop resource monitor
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - btop
params: []
---

You are installing btop, a resource monitor for CPU, memory, disks and network on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `btop --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install btop`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y btop` on Debian/Ubuntu, `sudo dnf install -y btop` on Fedora/RHEL. If the distribution has no btop package, download the release archive for the detected architecture (`uname -m`) from https://github.com/aristocratos/btop/releases/latest, verify it extracts cleanly, and install the `btop` binary to `/usr/local/bin` with `sudo install -m 0755`.
   - Any other platform: stop and report that this package does not support it.
4. Run `btop --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
