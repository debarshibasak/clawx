---
name: install-helm-docs
version: 1.0.0
description: Install helm-docs for generating Helm chart documentation
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-helm
provides:
  - helm-docs
params: []
---

You are installing helm-docs, a README generator for Helm charts on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `helm-docs --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install norwoodj/tap/helm-docs`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the release archive for the detected architecture (`uname -m`) from https://github.com/norwoodj/helm-docs/releases/latest, verify it extracts cleanly, and install the `helm-docs` binary to `/usr/local/bin` with `sudo install -m 0755`. The archive is named `helm-docs_<version>_Linux_<arch>.tar.gz`.
   - Any other platform: stop and report that this package does not support it.
4. Run `helm-docs --version` again to confirm the installation succeeded and report the installed version.

Do not generate documentation for any chart as part of this install.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
