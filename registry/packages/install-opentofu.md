---
name: install-opentofu
version: 1.0.0
description: Install the OpenTofu infrastructure-as-code CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tofu
params: []
---

You are installing OpenTofu, an open-source Terraform-compatible infrastructure tool on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `tofu version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install opentofu`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `tofu_<version>_linux_<arch>.zip` archive from https://github.com/opentofu/opentofu/releases/latest and install the `tofu` binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `tofu version` again to confirm the installation succeeded and report the installed version.

Do not run `tofu init`, `plan`, or `apply` in any directory.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
