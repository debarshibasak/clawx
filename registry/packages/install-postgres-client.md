---
name: install-postgres-client
version: 1.0.0
description: Install psql, the PostgreSQL interactive terminal
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - psql
params: []
---

You are installing the PostgreSQL client on the user's machine. Use the bash tool.

1. Check whether the PostgreSQL client is already installed by running `psql --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install libpq`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y postgresql-client`.
   - Fedora/RHEL: `sudo dnf install -y postgresql`.
   - Any other platform: stop and report that this package does not support it.

   Note: on macOS, Homebrew's `libpq` is keg-only; report the full path to `psql` (`$(brew --prefix libpq)/bin/psql`) rather than force-linking it.
4. Run `psql --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
