---
name: install-tableplus
version: 1.0.0
description: Install TablePlus, a GUI client for relational and NoSQL databases
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are installing TablePlus on the user's machine. Use the bash tool.

1. Check whether it is already installed: on macOS look for `/Applications/TablePlus.app`, on Linux run `which tableplus` or check for a `tableplus` package. If it is present, report the version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release`.
3. Install:
   - macOS: `brew install --cask tableplus`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: add the official TablePlus apt repository documented at https://tableplus.com/linux and install the `tableplus` package. On distributions without a supported package, stop and report that TablePlus does not ship a build for them.
   - Any other platform: stop and report that this package does not support it.
4. Confirm the installation and report the version and install location.

TablePlus is a commercial GUI application with a free tier limited in the number of open tabs and connections — mention this in the report. Launch nothing, create no connection, and never read or write the user's saved connection store: those entries hold live database credentials. Do not modify shell profiles or dotfiles.
