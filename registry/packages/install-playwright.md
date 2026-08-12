---
name: install-playwright
version: 1.0.0
description: Install the Playwright browser automation CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
provides:
  - playwright
params: []
---

You are installing the Playwright CLI for browser automation and end-to-end testing on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `playwright --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `npm install -g playwright`, then `playwright install chromium` to fetch a browser build.
   - Linux: `npm install -g playwright`, then `playwright install chromium` to fetch a browser build. On Debian/Ubuntu the browser may also need system libraries; report the `playwright install-deps` command rather than running it under sudo yourself.
   - Any other platform: stop and report that this package does not support it.
4. Run `playwright --version` again to confirm the installation succeeded and report the installed version.

Install only the Chromium browser build unless the user asks for more, and do not run any test or open any page.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
