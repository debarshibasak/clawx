---
name: install-ansible
version: 1.0.0
description: Install Ansible for configuration management and automation
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - ansible
params: []
---

You are installing Ansible on the user's machine. Use the bash tool.

1. Check whether Ansible is already installed by running `ansible --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install ansible`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y ansible`.
   - Fedora/RHEL: `sudo dnf install -y ansible`.
   - Any other platform: stop and report that this package does not support it.
4. Run `ansible --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
