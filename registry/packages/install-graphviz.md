---
name: install-graphviz
version: 1.0.0
description: Install Graphviz for rendering DOT graphs
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - dot
params: []
---

You are installing Graphviz, the graph visualization toolkit (provides `dot`) on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `dot -V`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install graphviz`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `sudo apt-get update && sudo apt-get install -y graphviz` on Debian/Ubuntu, `sudo dnf install -y graphviz` on Fedora/RHEL.
   - Any other platform: stop and report that this package does not support it.
4. Run `dot -V` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
