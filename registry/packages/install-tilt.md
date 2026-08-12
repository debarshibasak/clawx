---
name: install-tilt
version: 1.0.0
description: Install Tilt for local Kubernetes development loops
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kubectl
provides:
  - tilt
params: []
---

You are installing Tilt, a multi-service development environment for Kubernetes on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `tilt version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tilt-dev/tap/tilt`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/tilt-dev/tilt/releases/latest, verify it extracts cleanly, and install the `tilt` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `tilt.<version>.linux.<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `tilt version` again to confirm the installation succeeded and report the installed version.

Do not run `tilt up` — that starts deploying to whatever cluster the current kubectl context points at.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
