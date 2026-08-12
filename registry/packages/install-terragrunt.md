---
name: install-terragrunt
version: 1.0.0
description: Install Terragrunt for keeping Terraform configurations DRY
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-terraform
provides:
  - terragrunt
params: []
---

You are installing Terragrunt, a thin wrapper around Terraform/OpenTofu for DRY configurations on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `terragrunt --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install terragrunt`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/gruntwork-io/terragrunt/releases/latest, verify it extracts cleanly, and install the `terragrunt` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `terragrunt_linux_<arch>`; install it as `terragrunt`.
   - Any other platform: stop and report that this package does not support it.
4. Run `terragrunt --version` again to confirm the installation succeeded and report the installed version.

Do not run any Terragrunt command against real infrastructure.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
