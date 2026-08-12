---
name: install-git-lfs
version: 1.0.0
description: Install the Git Large File Storage extension
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - git-lfs
params: []
---

You are installing Git LFS on the user's machine. Use the bash tool.

1. Check whether Git LFS is already installed by running `git lfs version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install git-lfs`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y git-lfs`.
   - Fedora/RHEL: `sudo dnf install -y git-lfs`.
   - Any other platform: stop and report that this package does not support it.

   After installing, run `git lfs install` to activate the global filters and report what it changed.
4. Run `git lfs version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
