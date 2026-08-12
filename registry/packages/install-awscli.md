---
name: install-awscli
version: 1.0.0
description: Install the AWS command-line interface v2
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - aws
params: []
---

You are installing the AWS CLI on the user's machine. Use the bash tool.

1. Check whether the AWS CLI is already installed by running `aws --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install awscli`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: use the official bundled installer from https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html (download the zip for the machine architecture, unzip to a temp directory, run `sudo ./aws/install`).
   - Any other platform: stop and report that this package does not support it.
4. Run `aws --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
