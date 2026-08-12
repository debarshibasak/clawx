---
name: install-goreleaser
version: 1.0.0
description: Install GoReleaser for automating Go release builds
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-golang
provides:
  - goreleaser
params: []
---

You are installing GoReleaser, a release automation tool for Go projects on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `goreleaser --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install goreleaser`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/goreleaser/goreleaser/releases/latest, verify it extracts cleanly, and install the `goreleaser` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `goreleaser_Linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `goreleaser --version` again to confirm the installation succeeded and report the installed version.

Do not run `goreleaser release` or create any tags.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
