---
name: install-websocat
version: 1.0.0
description: Install websocat for interacting with WebSocket endpoints
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - websocat
params: []
---

You are installing websocat, a netcat-like CLI for WebSockets on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `websocat --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install websocat`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/vi/websocat/releases/latest, verify it extracts cleanly, and install the `websocat` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `websocat.<arch>-unknown-linux-musl`; install it as `websocat`.
   - Any other platform: stop and report that this package does not support it.
4. Run `websocat --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
