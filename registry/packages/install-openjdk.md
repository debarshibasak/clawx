---
name: install-openjdk
version: 1.0.0
description: Install the OpenJDK Java Development Kit
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - java
  - javac
params: []
---

You are installing OpenJDK on the user's machine. Use the bash tool.

1. Check whether OpenJDK is already installed by running `java -version && javac -version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install openjdk`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y default-jdk`.
   - Fedora/RHEL: `sudo dnf install -y java-latest-openjdk-devel`.
   - Any other platform: stop and report that this package does not support it.

   Note: on macOS, Homebrew prints a caveat about symlinking the JDK into `/Library/Java/JavaVirtualMachines`; relay it to the user rather than running the symlink command yourself.
4. Run `java -version && javac -version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
