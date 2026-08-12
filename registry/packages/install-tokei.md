---
name: install-tokei
version: 1.0.0
description: Install tokei for counting lines of code by language
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tokei
params: []
---

You are installing tokei on the user's machine. Use the bash tool.

1. Check whether tokei is already installed by running `tokei --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tokei`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y tokei`.
   - Fedora/RHEL: `sudo dnf install -y tokei`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `tokei`, download the latest release from https://github.com/XAMPPRocky/tokei/releases instead.
4. Run `tokei --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
