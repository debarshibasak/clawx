---
name: install-osv-scanner
version: 1.0.0
description: Install OSV-Scanner for dependency vulnerability scanning
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - osv-scanner
params: []
---

You are installing OSV-Scanner, a dependency vulnerability scanner backed by the OSV database on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `osv-scanner --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install osv-scanner`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/google/osv-scanner/releases/latest, verify it extracts cleanly, and install the `osv-scanner` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `osv-scanner_linux_<arch>`; install it as `osv-scanner`.
   - Any other platform: stop and report that this package does not support it.
4. Run `osv-scanner --version` again to confirm the installation succeeded and report the installed version.

Do not scan any project as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
