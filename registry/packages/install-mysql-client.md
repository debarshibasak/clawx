---
name: install-mysql-client
version: 1.0.0
description: Install the mysql command-line client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - mysql
params: []
---

You are installing the MySQL client on the user's machine. Use the bash tool.

1. Check whether the MySQL client is already installed by running `mysql --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install mysql-client`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y default-mysql-client`.
   - Fedora/RHEL: `sudo dnf install -y mysql`.
   - Any other platform: stop and report that this package does not support it.

   Note: on macOS, Homebrew's `mysql-client` is keg-only; report the full path to `mysql` (`$(brew --prefix mysql-client)/bin/mysql`) rather than force-linking it.
4. Run `mysql --version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
