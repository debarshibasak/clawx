---
name: install-asdf
version: 1.0.0
description: Install the asdf runtime version manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - asdf
params: []
---

You are installing asdf, a multi-language runtime version manager on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `asdf --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install asdf`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/asdf-vm/asdf/releases/latest, verify it extracts cleanly, and install the `asdf` binary to `/usr/local/bin` with `sudo install -m 0755`.
   - Any other platform: stop and report that this package does not support it.
4. Run `asdf --version` again to confirm the installation succeeded and report the installed version.

asdf needs its shims directory on `PATH`. Do not edit the user's shell profile: print the exact line they should add (`export PATH="${ASDF_DATA_DIR:-$HOME/.asdf}/shims:$PATH"`) and let them decide. Do not install any plugins or language versions.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
