---
name: install-sops
version: 1.0.0
description: Install SOPS for managing encrypted secret files
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - sops
params: []
---

You are installing SOPS, an editor for encrypted secret files on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `sops --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install sops`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/getsops/sops/releases/latest, verify it extracts cleanly, and install the `sops` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `sops-v<version>.linux.<arch>`; install it as `sops`.
   - Any other platform: stop and report that this package does not support it.
4. Run `sops --version` again to confirm the installation succeeded and report the installed version.

Do not create keys, and do not decrypt or re-encrypt any existing file.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
