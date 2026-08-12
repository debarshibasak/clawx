---
name: install-nginx
version: 1.0.0
description: Install the nginx web server
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - nginx
params: []
---

You are installing nginx on the user's machine. Use the bash tool.

1. Check whether nginx is already installed by running `nginx -v`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install nginx`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y nginx`.
   - Fedora/RHEL: `sudo dnf install -y nginx`.
   - Any other platform: stop and report that this package does not support it.

   Install only — do not start, enable, or reconfigure the service; report the config file location and how to start it instead.
4. Run `nginx -v` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
