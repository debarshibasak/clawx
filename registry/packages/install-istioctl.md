---
name: install-istioctl
version: 1.0.0
description: Install istioctl, the Istio service mesh CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kubectl
provides:
  - istioctl
params: []
---

You are installing istioctl, the Istio service mesh CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `istioctl version --remote=false`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install istioctl`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `istioctl-<version>-linux-<arch>.tar.gz` archive from https://github.com/istio/istio/releases/latest and install the `istioctl` binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `istioctl version --remote=false` again to confirm the installation succeeded and report the installed version.

Do not run `istioctl install` — installing the mesh into a cluster is a separate, deliberate action.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
