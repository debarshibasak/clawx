---
name: install-redis-cli
version: 1.0.0
description: Install redis-cli for talking to Redis servers
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - redis-cli
params: []
---

You are installing the Redis CLI on the user's machine. Use the bash tool.

1. Check whether the Redis CLI is already installed by running `redis-cli --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install redis`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y redis-tools`.
   - Fedora/RHEL: `sudo dnf install -y redis`.
   - Any other platform: stop and report that this package does not support it.
4. Run `redis-cli --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
