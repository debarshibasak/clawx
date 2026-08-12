---
name: install-rclone
version: 1.0.0
description: Install rclone for syncing files with cloud storage
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - rclone
params: []
---

You are installing rclone, a sync tool for cloud object storage on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `rclone version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install rclone`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y rclone` on Debian/Ubuntu, `sudo dnf install -y rclone` on Fedora/RHEL. If the distribution package is old or missing, download `rclone-current-linux-<arch>.zip` from https://downloads.rclone.org/ and install the binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `rclone version` again to confirm the installation succeeded and report the installed version.

Do not run `rclone config` and do not touch any existing `rclone.conf` — remotes hold credentials and are the user's to configure.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
