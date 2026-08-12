---
name: install-azure-cli
version: 1.0.0
description: Install the Microsoft Azure command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - az
params: []
---

You are installing the Azure CLI on the user's machine. Use the bash tool.

1. Check whether the Azure CLI is already installed by running `az version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install azure-cli`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: follow the official Microsoft repository setup from https://learn.microsoft.com/cli/azure/install-azure-cli-linux, then install `azure-cli` with apt.
   - Fedora/RHEL: follow the same document's dnf instructions.
   - Any other platform: stop and report that this package does not support it.
4. Run `az version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
