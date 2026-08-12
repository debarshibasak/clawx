---
name: install-fnm
version: 1.0.0
description: Install the fnm Node.js version manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - fnm
params: []
---

You are installing fnm, a fast Node.js version manager on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `fnm --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install fnm`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download `fnm-linux.zip` (or the matching architecture asset) from https://github.com/Schniz/fnm/releases/latest, unzip it, and install the `fnm` binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `fnm --version` again to confirm the installation succeeded and report the installed version.

fnm needs a shell hook to work. Do not edit the user's shell profile: print the line they should add (`eval "$(fnm env --use-on-cd)"`) and let them decide. Do not install any Node.js versions.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
