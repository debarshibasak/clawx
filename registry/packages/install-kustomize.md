---
name: install-kustomize
version: 1.0.0
description: Install kustomize for template-free Kubernetes configuration
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - kustomize
params: []
---

You are installing Kustomize on the user's machine. Use the bash tool.

1. Check whether Kustomize is already installed by running `kustomize version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install kustomize`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y kustomize`.
   - Fedora/RHEL: `sudo dnf install -y kustomize`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `kustomize`, use the official install script documented at https://kubectl.docs.kubernetes.io/installation/kustomize/binaries/.
4. Run `kustomize version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
