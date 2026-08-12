---
name: install-mitmproxy
version: 1.0.0
description: Install mitmproxy for inspecting HTTP(S) traffic during development
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - mitmproxy
params: []
---

You are installing mitmproxy, an interactive HTTPS proxy for inspecting your own traffic on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `mitmproxy --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install mitmproxy`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `pipx install mitmproxy`, or download the `mitmproxy-<version>-linux-<arch>.tar.gz` archive from https://mitmproxy.org/downloads/ and install the binaries to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `mitmproxy --version` again to confirm the installation succeeded and report the installed version.

Install the binaries only. Do not start the proxy, do not change any system or browser proxy settings, and do not install the mitmproxy CA certificate into any trust store — that is the user's explicit decision.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
