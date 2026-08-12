---
name: install-maven
version: 1.0.0
description: Install the Maven build tool for Java
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - mvn
params: []
---

You are installing Apache Maven on the user's machine. Use the bash tool.

1. Check whether Apache Maven is already installed by running `mvn -version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install maven`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y maven`.
   - Fedora/RHEL: `sudo dnf install -y maven`.
   - Any other platform: stop and report that this package does not support it.
4. Run `mvn -version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
