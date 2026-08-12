---
name: install-hugo
version: 1.0.0
description: Install the Hugo static site generator
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - hugo
params: []
---

You are installing Hugo, a static site generator on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `hugo version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install hugo`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `hugo_extended_<version>_linux-<arch>.tar.gz` archive from https://github.com/gohugoio/hugo/releases/latest and install the `hugo` binary to `/usr/local/bin` (distribution packages are usually several versions behind).
   - Any other platform: stop and report that this package does not support it.
4. Run `hugo version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
