---
name: install-caddy
version: 1.0.0
description: Install the Caddy web server
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - caddy
params: []
---

You are installing Caddy on the user's machine. Use the bash tool.

1. Check whether Caddy is already installed by running `caddy version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install caddy`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: follow the official repository setup from https://caddyserver.com/docs/install, then install `caddy` with apt.
   - Fedora/RHEL: use the dnf copr instructions from the same page.
   - Any other platform: stop and report that this package does not support it.
4. Run `caddy version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
