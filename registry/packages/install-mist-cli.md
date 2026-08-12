---
name: install-mist-cli
version: 1.0.0
description: Install mist-cli for downloading macOS installers and IPSW firmware
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - mist
params: []
---

You are installing mist-cli, a downloader for macOS installers and firmware on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `mist --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install mist-cli`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: stop and report that mist-cli is macOS-only.
   - Any other platform: stop and report that this package does not support it.
4. Run `mist --version` again to confirm the installation succeeded and report the installed version.

Do not download any installer or firmware image — those are multi-gigabyte transfers the administrator should start deliberately. Report `mist list installer` as the next command.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
