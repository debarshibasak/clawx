---
name: install-helm
version: 1.0.0
description: Install Helm, the Kubernetes package manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - helm
params: []
---

You are installing Helm on the user's machine. Use the bash tool.

1. Check whether Helm is already installed by running `helm version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install helm`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: run the official installer script from https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 — download it to a temp file, show the user a one-line summary of what it does, then execute it.
   - Any other platform: stop and report that this package does not support it.
4. Run `helm version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
