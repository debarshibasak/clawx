---
name: install-k9s
version: 1.0.0
description: Install k9s, a terminal UI for Kubernetes clusters
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - k9s
params: []
---

You are installing k9s on the user's machine. Use the bash tool.

1. Check whether k9s is already installed by running `k9s version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install k9s`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y k9s`.
   - Fedora/RHEL: `sudo dnf install -y k9s`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `k9s`, download the latest release from https://github.com/derailed/k9s/releases and place the binary in `/usr/local/bin` instead.
4. Run `k9s version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
