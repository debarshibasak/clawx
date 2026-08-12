---
name: install-argocd
version: 1.0.0
description: Install the Argo CD CLI for GitOps continuous delivery
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - argocd
params: []
---

You are installing the Argo CD CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `argocd version --client`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install argocd`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/argoproj/argo-cd/releases/latest, verify it extracts cleanly, and install the `argocd` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `argocd-linux-<arch>`; rename it to `argocd` when installing.
   - Any other platform: stop and report that this package does not support it.
4. Run `argocd version --client` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
