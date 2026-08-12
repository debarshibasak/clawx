---
name: install-restic
version: 1.0.0
description: Install the restic backup tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - restic
params: []
---

You are installing restic, a fast encrypted backup program on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `restic version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install restic`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y restic` on Debian/Ubuntu, `sudo dnf install -y restic` on Fedora/RHEL. If the distribution package is missing, download the release archive for the detected architecture (`uname -m`) from https://github.com/restic/restic/releases/latest, verify it extracts cleanly, and install the `restic` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bzip2-compressed binary named `restic_<version>_linux_<arch>.bz2`.
   - Any other platform: stop and report that this package does not support it.
4. Run `restic version` again to confirm the installation succeeded and report the installed version.

Do not initialize a repository and do not run a backup — that is the user's call.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
