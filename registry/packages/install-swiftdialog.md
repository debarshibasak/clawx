---
name: install-swiftdialog
version: 1.0.0
description: Install swiftDialog for building user-facing dialogs in management scripts
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - dialog
params: []
---

You are installing swiftDialog, which renders native macOS dialogs from scripts on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `dialog --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install swift-dialog`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: stop and report that swiftDialog is macOS-only.
   - Any other platform: stop and report that this package does not support it.
4. Run `dialog --version` again to confirm the installation succeeded and report the installed version.

swiftDialog is commonly used from Jamf, Intune, or Munki scripts to show enrollment and remediation prompts. Do not display any dialog as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
