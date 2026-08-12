---
name: install-nomad
version: 1.0.0
description: Install the HashiCorp Nomad CLI and agent binary
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - nomad
params: []
---

You are installing HashiCorp Nomad, a workload orchestrator on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `nomad version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install hashicorp/tap/nomad`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `nomad_<version>_linux_<arch>.zip` archive from https://releases.hashicorp.com/nomad/ and install the `nomad` binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `nomad version` again to confirm the installation succeeded and report the installed version.

Do not start an agent or join a cluster.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
