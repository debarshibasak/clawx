---
name: install-vegeta
version: 1.0.0
description: Install the Vegeta HTTP load testing tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - vegeta
params: []
---

You are installing Vegeta, an HTTP load testing tool on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `vegeta -version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install vegeta`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/tsenart/vegeta/releases/latest, verify it extracts cleanly, and install the `vegeta` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `vegeta_<version>_linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `vegeta -version` again to confirm the installation succeeded and report the installed version.

Do not send any traffic as part of this install. Load testing must only ever be pointed at systems the user owns or is authorized to test.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
