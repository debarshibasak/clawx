---
name: install-kubectx
version: 1.0.0
description: Install kubectx and kubens for fast Kubernetes context and namespace switching
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - kubectx
params: []
---

You are installing kubectx and kubens on the user's machine. Use the bash tool.

1. Check whether kubectx and kubens is already installed by running `kubectx --help`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install kubectx`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y kubectx`.
   - Fedora/RHEL: `sudo dnf install -y kubectx`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `kubectx`, install both scripts from https://github.com/ahmetb/kubectx as documented in its README.
4. Run `kubectx --help` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
