---
name: install-nats-cli
version: 1.0.0
description: Install the NATS command-line client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - nats
params: []
---

You are installing the NATS CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `nats --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install nats-io/nats-tools/nats`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/nats-io/natscli/releases/latest, verify it extracts cleanly, and install the `nats` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `nats-<version>-linux-<arch>.zip`.
   - Any other platform: stop and report that this package does not support it.
4. Run `nats --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
