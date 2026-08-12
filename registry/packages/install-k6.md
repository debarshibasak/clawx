---
name: install-k6
version: 1.0.0
description: Install the k6 load testing tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - k6
params: []
---

You are installing k6, a load testing tool on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `k6 version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install k6`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/grafana/k6/releases/latest, verify it extracts cleanly, and install the `k6` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `k6-v<version>-linux-<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `k6 version` again to confirm the installation succeeded and report the installed version.

Do not run a load test as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
