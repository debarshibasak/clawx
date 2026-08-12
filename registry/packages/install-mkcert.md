---
name: install-mkcert
version: 1.0.0
description: Install mkcert for locally-trusted development TLS certificates
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - mkcert
params: []
---

You are installing mkcert on the user's machine. Use the bash tool.

1. Check whether mkcert is already installed by running `mkcert -version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install mkcert`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y mkcert`.
   - Fedora/RHEL: `sudo dnf install -y mkcert`.
   - Any other platform: stop and report that this package does not support it.

   After installing, tell the user they can run `mkcert -install` to create a local CA, but do not run it yourself — it modifies the system trust store.
4. Run `mkcert -version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
