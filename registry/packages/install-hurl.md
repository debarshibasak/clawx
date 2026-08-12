---
name: install-hurl
version: 1.0.0
description: Install Hurl for running and testing HTTP requests from files
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - hurl
params: []
---

You are installing Hurl, a CLI that runs HTTP requests defined in plain text on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `hurl --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install hurl`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `.deb` package or `hurl-<version>-<arch>-unknown-linux-gnu.tar.gz` archive from https://github.com/Orange-OpenSource/hurl/releases/latest and install it.
   - Any other platform: stop and report that this package does not support it.
4. Run `hurl --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
