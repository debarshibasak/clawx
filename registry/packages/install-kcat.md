---
name: install-kcat
version: 1.0.0
description: Install kcat, the Kafka command-line producer and consumer
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - kcat
params: []
---

You are installing kcat (formerly kafkacat), a CLI producer/consumer for Apache Kafka on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `kcat -V`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install kcat`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y kcat` on Debian/Ubuntu, `sudo dnf install -y kcat` on Fedora/RHEL. If the package is unavailable, report that and stop — building kcat from source is out of scope for this package.
   - Any other platform: stop and report that this package does not support it.
4. Run `kcat -V` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
