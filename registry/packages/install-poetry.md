---
name: install-poetry
version: 1.0.0
description: Install Poetry, the Python packaging and dependency manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - poetry
params: []
---

You are installing Poetry on the user's machine. Use the bash tool.

1. Check whether Poetry is already installed by running `poetry --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install poetry`.
3. Otherwise use the official installer: `pipx install poetry`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   This package installs Poetry through pipx for clean isolation, so `pipx` must be present (it is declared as a dependency).
5. Verify with `poetry --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
