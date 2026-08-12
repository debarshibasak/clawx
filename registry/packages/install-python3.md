---
name: install-python3
version: 1.0.0
description: Install Python 3 with pip and venv support
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - python3
params: []
---

You are installing Python 3 on the user's machine. Use the bash tool.

1. Check whether Python 3 is already installed by running `python3 --version && python3 -m pip --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install python`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y python3 python3-pip python3-venv`.
   - Fedora/RHEL: `sudo dnf install -y python3 python3-pip`.
   - Any other platform: stop and report that this package does not support it.
4. Run `python3 --version && python3 -m pip --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
