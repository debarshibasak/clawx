---
name: install-tflint
version: 1.0.0
description: Install TFLint, a Terraform linter
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tflint
params: []
---

You are installing TFLint on the user's machine. Use the bash tool.

1. Check whether TFLint is already installed by running `tflint --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tflint`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y tflint`.
   - Fedora/RHEL: `sudo dnf install -y tflint`.
   - Any other platform: stop and report that this package does not support it.

   If the distribution's package manager does not provide `tflint`, use the official install script documented at https://github.com/terraform-linters/tflint.
4. Run `tflint --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
