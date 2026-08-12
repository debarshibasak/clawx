---
name: install-kubeseal
version: 1.0.0
description: Install kubeseal for encrypting Kubernetes Sealed Secrets
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kubectl
provides:
  - kubeseal
params: []
---

You are installing kubeseal, the client for Bitnami Sealed Secrets on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `kubeseal --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install kubeseal`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/bitnami-labs/sealed-secrets/releases/latest, verify it extracts cleanly, and install the `kubeseal` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `kubeseal-<version>-linux-<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `kubeseal --version` again to confirm the installation succeeded and report the installed version.

Do not install the sealed-secrets controller into a cluster and do not seal or read any secret.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
