---
name: install-fleetctl
version: 1.0.0
description: Install fleetctl, the Fleet (osquery MDM) command-line client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - fleetctl
params: []
---

You are installing fleetctl, the CLI for the Fleet device management server on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `fleetctl --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: download `fleetctl_v<version>_macos.zip` (universal) from https://github.com/fleetdm/fleet/releases/latest and install the `fleetctl` binary to `/usr/local/bin`.
   - Linux: download `fleetctl_v<version>_linux_<arch>.tar.gz` from https://github.com/fleetdm/fleet/releases/latest and install the `fleetctl` binary to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `fleetctl --version` again to confirm the installation succeeded and report the installed version.

The old `npm install -g fleetctl` path is deprecated; use the release binary. Do not run `fleetctl config set` or `fleetctl login` — pointing the CLI at a Fleet server and holding its token is the administrator's deliberate step.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
