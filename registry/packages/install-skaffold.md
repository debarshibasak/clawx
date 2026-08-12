---
name: install-skaffold
version: 1.0.0
description: Install Skaffold for iterative Kubernetes application development
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - skaffold
params: []
---

You are installing Skaffold on the user's machine. Use the bash tool.

1. Check whether Skaffold is already installed by running `skaffold version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install skaffold`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the latest release binary as documented at https://skaffold.dev/docs/install/ and install it to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `skaffold version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
