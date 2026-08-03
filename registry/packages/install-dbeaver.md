---
name: install-dbeaver
version: 1.0.0
description: Install DBeaver Community Edition, a free universal database GUI client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are installing DBeaver Community Edition on the user's machine. Use the bash tool.

1. Check whether it is already installed: on macOS look for `/Applications/DBeaverEE.app` or `/Applications/DBeaver.app`, on Linux run `which dbeaver` or check for a `dbeaver-ce` package. If it is present, report the version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install --cask dbeaver-community`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: download the `dbeaver-ce_<version>_<arch>.deb` package from https://dbeaver.io/download/ and install it with `sudo dpkg -i`, or use the official apt repository if it is already configured.
   - Fedora/RHEL: install the `.rpm` from the same download page with `sudo rpm -i`.
   - Any other platform: stop and report that this package does not support it.
4. Confirm the installation and report the version and install location.

DBeaver bundles a JRE in the packaged builds, so no separate Java install is needed — say so if the user asks. Launch nothing, create no connection, and never read or write `~/.local/share/DBeaverData`: it holds saved database credentials. Do not modify shell profiles or dotfiles.
