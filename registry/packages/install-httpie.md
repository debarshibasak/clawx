---
name: install-httpie
version: 1.0.0
description: Install HTTPie, a human-friendly HTTP client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - http
params: []
---

You are installing HTTPie on the user's machine. Use the bash tool.

1. Check whether HTTPie is already installed by running `http --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install httpie`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y httpie`.
   - Fedora/RHEL: `sudo dnf install -y httpie`.
   - Any other platform: stop and report that this package does not support it.
4. Run `http --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
