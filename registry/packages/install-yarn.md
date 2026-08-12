---
name: install-yarn
version: 1.0.0
description: Install the Yarn package manager via corepack
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - yarn
params: []
---

You are installing Yarn, the JavaScript package manager, via Node.js corepack on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `yarn --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `corepack enable && corepack prepare yarn@stable --activate`.
   - Linux: `corepack enable && corepack prepare yarn@stable --activate`. If corepack cannot write to the Node.js install directory, report the permission error and suggest `npm install -g yarn` instead of re-running under sudo.
   - Any other platform: stop and report that this package does not support it.
4. Run `yarn --version` again to confirm the installation succeeded and report the installed version.

Do not install dependencies for any project and do not modify a project's `packageManager` field.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
