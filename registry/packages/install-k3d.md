---
name: install-k3d
version: 1.0.0
description: Install k3d for running k3s Kubernetes clusters in Docker
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-docker
  - install-kubectl
provides:
  - k3d
params: []
---

You are installing k3d, which runs k3s Kubernetes clusters inside Docker on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `k3d version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install k3d`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/k3d-io/k3d/releases/latest, verify it extracts cleanly, and install the `k3d` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `k3d-linux-<arch>`; install it as `k3d`.
   - Any other platform: stop and report that this package does not support it.
4. Run `k3d version` again to confirm the installation succeeded and report the installed version.

Do not create a cluster as part of this install; report the `k3d cluster create` command instead.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
