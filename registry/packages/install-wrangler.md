---
name: install-wrangler
version: 1.0.0
description: Install Wrangler, the Cloudflare Workers CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - wrangler
params: []
---

You are installing Wrangler, the Cloudflare Workers CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `wrangler --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g wrangler`.
   - Linux: `npm install -g wrangler`.
   - Any other platform: stop and report that this package does not support it.
4. Run `wrangler --version` again to confirm the installation succeeded and report the installed version.

Do not run `wrangler login` and do not deploy anything.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
