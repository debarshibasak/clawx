---
name: install-firebase-cli
version: 1.0.0
description: Install the Firebase command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - firebase
params: []
---

You are installing the Firebase CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `firebase --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g firebase-tools`.
   - Linux: `npm install -g firebase-tools`.
   - Any other platform: stop and report that this package does not support it.
4. Run `firebase --version` again to confirm the installation succeeded and report the installed version.

Do not run `firebase login` and do not initialize a project.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
