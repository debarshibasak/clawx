---
name: install-tmux
version: 1.0.0
description: Install tmux, a terminal multiplexer
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tmux
params: []
---

You are installing tmux on the user's machine. Use the bash tool.

1. Check whether tmux is already installed by running `tmux -V`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tmux`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y tmux`.
   - Fedora/RHEL: `sudo dnf install -y tmux`.
   - Any other platform: stop and report that this package does not support it.
4. Run `tmux -V` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
