---
name: install-vault-cli
version: 1.0.0
description: Install the HashiCorp Vault command-line client
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - vault
params: []
---

You are installing the Vault CLI on the user's machine. Use the bash tool.

1. Check whether the Vault CLI is already installed by running `vault version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew tap hashicorp/tap && brew install hashicorp/tap/vault`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: follow the official HashiCorp repository setup from https://developer.hashicorp.com/vault/install for the detected distribution, then install `vault` with the system package manager.
   - Any other platform: stop and report that this package does not support it.
4. Run `vault version` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
