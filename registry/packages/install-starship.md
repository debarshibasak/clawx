---
name: install-starship
version: 1.0.0
description: Install the Starship cross-shell prompt
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - starship
params: []
---

You are installing Starship on the user's machine. Use the bash tool.

1. Check whether Starship is already installed by running `starship --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install starship`.
3. Otherwise use the official installer: `curl -sS https://starship.rs/install.sh | sh`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   Tell the user which init line their shell rc needs (`starship init <shell>`), but do not edit their dotfiles.
5. Verify with `starship --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
