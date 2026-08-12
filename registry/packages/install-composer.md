---
name: install-composer
version: 1.0.0
description: Install Composer, the PHP dependency manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - composer
params: []
---

You are installing Composer on the user's machine. Use the bash tool.

1. Check whether Composer is already installed by running `composer --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install composer`.
3. Otherwise use the official installer: `the official four-line installer from https://getcomposer.org/download/ (download, verify the SHA-384 checksum, run, remove)`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   After the checksum-verified install, move `composer.phar` to `/usr/local/bin/composer`.
5. Verify with `composer --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
