---
name: install-ollama
version: 1.0.0
description: Install Ollama for running language models locally
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - ollama
params: []
---

You are installing Ollama, a local runner for open-weight language models on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `ollama --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install ollama`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `curl -fsSL https://ollama.com/install.sh | sh` (the official installer). Show the user the command before running it.
   - Any other platform: stop and report that this package does not support it.
4. Run `ollama --version` again to confirm the installation succeeded and report the installed version.

Do not pull any model — models are multi-gigabyte downloads and the choice is the user's. Report the `ollama pull <model>` command instead.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
