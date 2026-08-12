---
name: install-pyenv
version: 1.0.0
description: Install pyenv, the Python version manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - pyenv
params: []
---

You are installing pyenv on the user's machine. Use the bash tool.

1. Check whether pyenv is already installed by running `pyenv --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install pyenv`.
3. Otherwise use the official installer: `curl -fsSL https://pyenv.run | bash`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   Relay the shell-init lines the installer prints; pyenv is not usable until the user adds them.
5. Verify with `pyenv --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
