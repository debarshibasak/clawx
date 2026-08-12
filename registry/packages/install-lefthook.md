---
name: install-lefthook
version: 1.0.0
description: Install the lefthook git hooks manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - lefthook
params: []
---

You are installing lefthook, a fast polyglot git hooks manager on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `lefthook version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install lefthook`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/evilmartians/lefthook/releases/latest, verify it extracts cleanly, and install the `lefthook` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `lefthook_<version>_Linux_<arch>`; install it as `lefthook`.
   - Any other platform: stop and report that this package does not support it.
4. Run `lefthook version` again to confirm the installation succeeded and report the installed version.

Do not run `lefthook install` in any repository — wiring up hooks is a per-project decision.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
