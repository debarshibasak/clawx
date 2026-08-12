---
name: install-zig
version: 1.0.0
description: Install the Zig compiler toolchain
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - zig
params: []
---

You are installing the Zig compiler and toolchain on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `zig version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install zig`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `zig-linux-<arch>-<version>.tar.xz` archive linked from https://ziglang.org/download/, extract it under `/usr/local/lib/zig`, and symlink the `zig` binary into `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `zig version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
