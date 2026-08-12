---
name: install-git-filter-repo
version: 1.0.0
description: Install git-filter-repo for rewriting git history
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
provides:
  - git-filter-repo
params: []
---

You are installing git-filter-repo, the recommended tool for rewriting git history on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `git filter-repo --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install git-filter-repo`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y git-filter-repo` on Debian/Ubuntu, `sudo dnf install -y git-filter-repo` on Fedora/RHEL. If no distribution package exists, `pipx install git-filter-repo`.
   - Any other platform: stop and report that this package does not support it.
4. Run `git filter-repo --version` again to confirm the installation succeeded and report the installed version.

Do not rewrite any repository — history rewriting is destructive and is always the user's explicit call.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
