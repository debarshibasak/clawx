---
name: install-tfsec
version: 1.0.0
description: Install tfsec for static analysis of Terraform code
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - tfsec
params: []
---

You are installing tfsec, a static analyzer for Terraform code on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `tfsec --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install tfsec`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/aquasecurity/tfsec/releases/latest, verify it extracts cleanly, and install the `tfsec` binary to `/usr/local/bin` with `sudo install -m 0755`. The asset is a bare binary named `tfsec-linux-<arch>`; install it as `tfsec`.
   - Any other platform: stop and report that this package does not support it.
4. Run `tfsec --version` again to confirm the installation succeeded and report the installed version.

tfsec is in maintenance mode and its checks have moved into Trivy — mention this to the user and point at the `install-trivy` package as the longer-term option. Do not scan anything as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
