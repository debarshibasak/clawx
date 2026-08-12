---
name: install-glab
version: 1.0.0
description: Install glab, the GitLab command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - glab
params: []
---

You are installing glab, the GitLab CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `glab --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install glab`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `.deb`/`.rpm` package or the `glab_<version>_linux_<arch>.tar.gz` archive for the detected architecture from https://gitlab.com/gitlab-org/cli/-/releases and install it (`sudo dpkg -i`, `sudo rpm -i`, or extract and `sudo install -m 0755 bin/glab /usr/local/bin`).
   - Any other platform: stop and report that this package does not support it.
4. Run `glab --version` again to confirm the installation succeeded and report the installed version.

Do not run `glab auth login` — authentication is the user's call.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
