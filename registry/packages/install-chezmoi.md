---
name: install-chezmoi
version: 1.0.0
description: Install the chezmoi dotfiles manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - chezmoi
params: []
---

You are installing chezmoi, a dotfiles manager on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `chezmoi --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install chezmoi`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/twpayne/chezmoi/releases/latest, verify it extracts cleanly, and install the `chezmoi` binary to `/usr/local/bin` with `sudo install -m 0755`.
   - Any other platform: stop and report that this package does not support it.
4. Run `chezmoi --version` again to confirm the installation succeeded and report the installed version.

Do not run `chezmoi init` and do not touch any existing dotfiles — installing the binary is the whole job.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
