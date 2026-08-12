---
name: install-ffmpeg
version: 1.0.0
description: Install FFmpeg for audio and video processing
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - ffmpeg
params: []
---

You are installing FFmpeg on the user's machine. Use the bash tool.

1. Check whether FFmpeg is already installed by running `ffmpeg -version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install ffmpeg`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Debian/Ubuntu: `sudo apt-get update && sudo apt-get install -y ffmpeg`.
   - Fedora/RHEL: `sudo dnf install -y ffmpeg`.
   - Any other platform: stop and report that this package does not support it.

   Note: on Fedora/RHEL, FFmpeg may require the RPM Fusion repository; if `dnf install` cannot find it, report that to the user instead of enabling third-party repositories yourself.
4. Run `ffmpeg -version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
