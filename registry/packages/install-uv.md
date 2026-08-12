---
name: install-uv
version: 1.0.0
description: Install uv, an extremely fast Python package and project manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - uv
params: []
---

You are installing uv on the user's machine. Use the bash tool.

1. Check whether uv is already installed by running `uv --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install uv`.
3. Otherwise use the official installer: `curl -LsSf https://astral.sh/uv/install.sh | sh`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
5. Verify with `uv --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
