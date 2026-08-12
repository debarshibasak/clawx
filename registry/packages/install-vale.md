---
name: install-vale
version: 1.0.0
description: Install Vale for linting prose and documentation
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - vale
params: []
---

You are installing Vale, a syntax-aware linter for prose on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `vale --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install vale`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/errata-ai/vale/releases/latest, verify it extracts cleanly, and install the `vale` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `vale_<version>_Linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `vale --version` again to confirm the installation succeeded and report the installed version.

Do not create a `.vale.ini` or download style packages — that is a per-project decision.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
