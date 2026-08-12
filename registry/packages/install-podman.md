---
name: install-podman
version: 1.0.0
description: Install the Podman container engine
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - podman
params: []
---

You are installing Podman, a daemonless container engine on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `podman --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install podman`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y podman` on Debian/Ubuntu, `sudo dnf install -y podman` on Fedora/RHEL.
   - Any other platform: stop and report that this package does not support it.
4. Run `podman --version` again to confirm the installation succeeded and report the installed version.

On macOS, Podman also needs a Linux VM (`podman machine init && podman machine start`). Do not run those commands: report them and let the user decide, since initializing a machine downloads an image and allocates CPU, memory, and disk.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
