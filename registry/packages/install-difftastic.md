---
name: install-difftastic
version: 1.0.0
description: Install difftastic, a syntax-aware diff tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - difft
params: []
---

You are installing difftastic, a structural (syntax-aware) diff tool on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `difft --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install difftastic`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/Wilfred/difftastic/releases/latest, verify it extracts cleanly, and install the `difft` binary to `/usr/local/bin` with `sudo install -m 0755`.
   - Any other platform: stop and report that this package does not support it.
4. Run `difft --version` again to confirm the installation succeeded and report the installed version.

Do not wire difftastic into the user's git config — print the `git config --global diff.external difft` command and let them run it.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
