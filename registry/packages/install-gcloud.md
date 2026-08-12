---
name: install-gcloud
version: 1.0.0
description: Install the Google Cloud CLI (gcloud)
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - gcloud
params: []
---

You are installing the Google Cloud CLI (gcloud) on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `gcloud version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install --cask google-cloud-sdk`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the versioned archive linked from https://cloud.google.com/sdk/docs/install for the detected architecture, extract it to `$HOME/google-cloud-sdk`, and run `./google-cloud-sdk/install.sh --quiet --path-update=false --command-completion=false`.
   - Any other platform: stop and report that this package does not support it.
4. Run `gcloud version` again to confirm the installation succeeded and report the installed version.

Do not run `gcloud init` or `gcloud auth login` — authentication is the user's call. If the install did not put `gcloud` on `PATH`, print the export line the user should add to their shell profile instead of editing it yourself.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
