---
name: install-packer
version: 1.0.0
description: Install HashiCorp Packer for building machine images
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - packer
params: []
---

You are installing Packer on the user's machine. Use the bash tool.

1. Check whether Packer is already installed by running `packer version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew tap hashicorp/tap && brew install hashicorp/tap/packer`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: follow the official HashiCorp repository setup from https://developer.hashicorp.com/packer/install for the detected distribution, then install `packer` with the system package manager.
   - Any other platform: stop and report that this package does not support it.
4. Run `packer version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
