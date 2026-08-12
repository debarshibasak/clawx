---
name: install-cosign
version: 1.0.0
description: Install cosign for signing and verifying container images
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - cosign
params: []
---

You are installing cosign, the Sigstore container signing and verification tool on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `cosign version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install cosign`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/sigstore/cosign/releases/latest, verify it extracts cleanly, and install the `cosign` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is named `cosign-linux-<arch>`; install it as `cosign`.
   - Any other platform: stop and report that this package does not support it.
4. Run `cosign version` again to confirm the installation succeeded and report the installed version.

Do not generate key pairs and do not sign anything.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
