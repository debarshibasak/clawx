---
name: install-ruff
version: 1.0.0
description: Install the Ruff Python linter and formatter
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - ruff
params: []
---

You are installing Ruff, an extremely fast Python linter and formatter on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `ruff --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install ruff` (or `pipx install ruff`).
   - Linux: `pipx install ruff`, or download the release archive for the detected architecture (`uname -m`) from https://github.com/astral-sh/ruff/releases/latest, verify it extracts cleanly, and install the `ruff` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `ruff-<arch>-unknown-linux-gnu.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `ruff --version` again to confirm the installation succeeded and report the installed version.

Do not lint or reformat any file as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
