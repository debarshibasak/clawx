---
name: install-pgcli
version: 1.0.0
description: Install pgcli, an enhanced PostgreSQL command-line client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - pgcli
params: []
---

You are installing pgcli, a PostgreSQL client with autocompletion and syntax highlighting on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `pgcli --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install pgcli` (or `brew install pgcli`).
   - Linux: `pipx install pgcli`.
   - Any other platform: stop and report that this package does not support it.
4. Run `pgcli --version` again to confirm the installation succeeded and report the installed version.

Do not connect to any database and do not read or write `~/.pgpass`.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
