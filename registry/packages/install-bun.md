---
name: install-bun
version: 1.0.0
description: Install the Bun JavaScript runtime and package manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - bun
params: []
---

You are installing Bun on the user's machine. Use the bash tool.

1. Check whether Bun is already installed by running `bun --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install oven-sh/bun/bun`.
3. Otherwise use the official installer: `curl -fsSL https://bun.sh/install | bash`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   The installer places the binary under `$HOME/.bun/bin`.
5. Verify with `bun --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
