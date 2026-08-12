---
name: install-nodejs
version: 1.0.0
description: Install the Node.js JavaScript runtime and npm
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - node
  - npm
params: []
---

You are installing Node.js on the user's machine. Use the bash tool.

1. Check whether Node.js is already installed by running `node --version && npm --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install node`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y nodejs npm`.
   - Fedora/RHEL: `sudo dnf install -y nodejs`.
   - Any other platform: stop and report that this package does not support it.

   Note: distribution packages may lag the latest LTS; if the user needs a specific version, suggest the `install-nvm` package instead of adding third-party repositories.
4. Run `node --version && npm --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
