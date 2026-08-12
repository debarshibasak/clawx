---
name: install-tealdeer
version: 1.0.0
description: Install tealdeer, a fast tldr pages client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tldr
params: []
---

You are installing tealdeer, a fast client for the tldr community command examples on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `tldr --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tealdeer`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/tealdeer-rs/tealdeer/releases/latest, verify it extracts cleanly, and install the `tldr` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `tealdeer-linux-<arch>-musl`; install it as `tldr`.
   - Any other platform: stop and report that this package does not support it.
4. Run `tldr --version` again to confirm the installation succeeded and report the installed version.

After installing, run `tldr --update` once to download the pages cache, then report a sample lookup such as `tldr tar`.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
