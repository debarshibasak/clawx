---
name: install-netlify-cli
version: 1.0.0
description: Install the Netlify command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - netlify
params: []
---

You are installing the Netlify CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `netlify --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g netlify-cli`.
   - Linux: `npm install -g netlify-cli`.
   - Any other platform: stop and report that this package does not support it.
4. Run `netlify --version` again to confirm the installation succeeded and report the installed version.

Do not run `netlify login` or link a site.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
