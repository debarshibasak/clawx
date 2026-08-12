---
name: install-stripe-cli
version: 1.0.0
description: Install the Stripe command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - stripe
params: []
---

You are installing the Stripe CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `stripe version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install stripe/stripe-cli/stripe`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `stripe_<version>_linux_<arch>.tar.gz` archive from https://github.com/stripe/stripe-cli/releases/latest and install the `stripe` binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `stripe version` again to confirm the installation succeeded and report the installed version.

Do not run `stripe login`, do not read or write API keys, and do not start webhook forwarding.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
