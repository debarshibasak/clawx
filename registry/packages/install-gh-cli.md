---
name: install-gh-cli
version: 1.0.0
description: Install gh, the official GitHub command-line tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - gh
params: []
---

You are installing the GitHub CLI on the user's machine. Use the bash tool.

1. Check whether the GitHub CLI is already installed by running `gh --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install gh`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: follow the official apt repository setup from https://github.com/cli/cli/blob/trunk/docs/install_linux.md (add GitHub's keyring and apt source, then `sudo apt-get install gh`).
   - Fedora/RHEL: `sudo dnf install -y gh`.
   - Any other platform: stop and report that this package does not support it.
4. Run `gh --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
