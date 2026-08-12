---
name: install-cloudflared
version: 1.0.0
description: Install the cloudflared Cloudflare Tunnel client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - cloudflared
params: []
---

You are installing cloudflared, the Cloudflare Tunnel client on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `cloudflared --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install cloudflared`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `.deb` (Debian/Ubuntu) or `.rpm` (Fedora/RHEL) package for the detected architecture from https://github.com/cloudflare/cloudflared/releases/latest and install it with `sudo dpkg -i` or `sudo rpm -i`.
   - Any other platform: stop and report that this package does not support it.
4. Run `cloudflared --version` again to confirm the installation succeeded and report the installed version.

Do not create, run, or authenticate a tunnel.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
