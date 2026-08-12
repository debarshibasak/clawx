---
name: install-vercel-cli
version: 1.0.0
description: Install the Vercel command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - vercel
params: []
---

You are installing the Vercel CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `vercel --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g vercel`.
   - Linux: `npm install -g vercel`.
   - Any other platform: stop and report that this package does not support it.
4. Run `vercel --version` again to confirm the installation succeeded and report the installed version.

Do not run `vercel login` or link a project.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
