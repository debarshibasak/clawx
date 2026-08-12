---
name: install-syft
version: 1.0.0
description: Install Syft for generating software bills of materials
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - syft
params: []
---

You are installing Syft, an SBOM generator for container images and filesystems on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `syft version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install syft`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/anchore/syft/releases/latest, verify it extracts cleanly, and install the `syft` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `syft_<version>_linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `syft version` again to confirm the installation succeeded and report the installed version.

Do not generate an SBOM as part of this install — the `sbom-generate` package does that.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
