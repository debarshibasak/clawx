---
name: install-flux
version: 1.0.0
description: Install the Flux GitOps CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kubectl
provides:
  - flux
params: []
---

You are installing the Flux CLI for GitOps on Kubernetes on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `flux --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install fluxcd/tap/flux`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/fluxcd/flux2/releases/latest, verify it extracts cleanly, and install the `flux` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `flux_<version>_linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `flux --version` again to confirm the installation succeeded and report the installed version.

Do not run `flux bootstrap` or install any controllers into a cluster.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
