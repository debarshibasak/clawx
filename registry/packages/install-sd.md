---
name: install-sd
version: 1.0.0
description: Install sd, a simpler alternative to sed for find-and-replace
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - sd
params: []
---

You are installing sd, an intuitive find-and-replace CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `sd --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install sd`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/chmln/sd/releases/latest, verify it extracts cleanly, and install the `sd` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `sd-<version>-<arch>-unknown-linux-musl.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `sd --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
