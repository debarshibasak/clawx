---
name: install-gitleaks
version: 1.0.0
description: Install gitleaks for detecting secrets in git repositories
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - gitleaks
params: []
---

You are installing gitleaks, a secret scanner for git repositories on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `gitleaks version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install gitleaks`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/gitleaks/gitleaks/releases/latest, verify it extracts cleanly, and install the `gitleaks` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `gitleaks_<version>_linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `gitleaks version` again to confirm the installation succeeded and report the installed version.

Do not scan any repository as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
