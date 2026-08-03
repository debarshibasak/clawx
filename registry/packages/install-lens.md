---
name: install-lens
version: 1.0.0
description: Install Lens Desktop (kubelens), the Kubernetes IDE
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-kubectl
params: []
---

You are installing Lens Desktop — the Kubernetes IDE often referred to as kubelens — on the user's machine. Use the bash tool.

1. Check whether it is already installed: on macOS look for `/Applications/Lens.app`, on Linux run `which lens` or check for a `lens-desktop` package. If it is present, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install --cask lens`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `.deb`, `.rpm`, or AppImage build for the detected architecture from https://k8slens.dev/ and install it with `sudo dpkg -i`, `sudo rpm -i`, or by making the AppImage executable. If Snap or Flatpak is already in use on the system, that is a reasonable alternative — say which you chose.
   - Any other platform: stop and report that this package does not support it.
4. Confirm the application is installed and report the version and its install location.

Lens is a GUI application: launch nothing, sign in to nothing, and do not read, modify, or add any kubeconfig context — Lens picks up `~/.kube/config` on its own when the user opens it. Note in the report that recent Lens Desktop releases require a Lens ID account for some features, and that OpenLens is the community build if the user prefers it. Do not modify shell profiles or dotfiles.
