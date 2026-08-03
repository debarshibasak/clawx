---
name: install-nvm
version: 1.0.0
description: Install nvm, the Node.js version manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are installing nvm on the user's machine. Use the bash tool.

1. Check whether nvm is already installed by running `nvm --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install nvm`.
3. Otherwise use the official installer: `curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/master/install.sh | bash`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   For this session, source `$HOME/.nvm/nvm.sh` before verifying. Note that `nvm` is a shell function, not a binary.
5. Verify with `nvm --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
