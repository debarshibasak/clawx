---
name: install-sqlite
version: 1.0.0
description: Install the SQLite command-line shell
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - sqlite3
params: []
---

You are installing SQLite on the user's machine. Use the bash tool.

1. Check whether SQLite is already installed by running `sqlite3 --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install sqlite`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y sqlite3`.
   - Fedora/RHEL: `sudo dnf install -y sqlite`.
   - Any other platform: stop and report that this package does not support it.
4. Run `sqlite3 --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
