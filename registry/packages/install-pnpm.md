---
name: install-pnpm
version: 1.0.0
description: Install the pnpm package manager for Node.js
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - pnpm
params: []
---

You are installing pnpm on the user's machine. Use the bash tool.

1. Check whether pnpm is already installed by running `pnpm --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install pnpm`.
3. Otherwise use the official installer: `curl -fsSL https://get.pnpm.io/install.sh | sh -`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   If Node.js with corepack is already present, `corepack enable pnpm` is an acceptable alternative — mention it to the user.
5. Verify with `pnpm --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
