---
name: install-osquery
version: 1.0.0
description: Install osquery for endpoint inventory and compliance queries
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - osqueryi
params: []
---

You are installing osquery, which exposes the operating system as a SQL database on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `osqueryi --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install --cask osquery`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `.deb` or `.rpm` package for the detected architecture from https://github.com/osquery/osquery/releases/latest and install it with `sudo dpkg -i` or `sudo rpm -i`.
   - Any other platform: stop and report that this package does not support it.
4. Run `osqueryi --version` again to confirm the installation succeeded and report the installed version.

Install the binaries only. Do not enable or start the `osqueryd` daemon, do not write an `osquery.conf`, and do not enroll the host with any server — scheduled collection is a fleet-wide decision, not something to switch on during an install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
