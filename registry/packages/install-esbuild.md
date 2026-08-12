---
name: install-esbuild
version: 1.0.0
description: Install the esbuild JavaScript bundler
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - esbuild
params: []
---

You are installing esbuild, a very fast JavaScript/TypeScript bundler on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `esbuild --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g esbuild` (or `brew install esbuild`).
   - Linux: `npm install -g esbuild`.
   - Any other platform: stop and report that this package does not support it.
4. Run `esbuild --version` again to confirm the installation succeeded and report the installed version.

If the global npm prefix is not writable, report the permission error and suggest a user-writable prefix rather than running npm under sudo.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
