---
name: install-santa
version: 1.0.0
description: Install Santa, the macOS binary allow/deny listing agent
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - santactl
params: []
---

You are installing Santa, the macOS binary authorization system on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `/usr/local/bin/santactl version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install --cask santa`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: stop and report that Santa is macOS-only.
   - Any other platform: stop and report that this package does not support it.
4. Run `/usr/local/bin/santactl version` again to confirm the installation succeeded and report the installed version.

Santa ships in MONITOR mode, which logs but blocks nothing. Leave it there: do not switch it to LOCKDOWN, do not write rules, and do not sync it to a control server. Flipping a binary authorization agent into blocking mode without a tested allowlist locks the user out of their own tools, and on a managed fleet it is a change that belongs in the MDM, not in an install. Report the current mode (`santactl status`) and stop there.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
