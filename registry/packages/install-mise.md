---
name: install-mise
version: 1.0.0
description: Install the mise dev tool version manager
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - mise
params: []
---

You are installing mise, a polyglot dev-tool and runtime version manager on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `mise --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install mise`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: `curl -fsSL https://mise.run | sh` (the official installer, which installs to `~/.local/bin`). Show the user the command before running it.
   - Any other platform: stop and report that this package does not support it.
4. Run `mise --version` again to confirm the installation succeeded and report the installed version.

mise needs a shell hook. Do not edit the user's shell profile: print the line they should add (`eval "$(mise activate bash)"`, or the zsh/fish equivalent) and let them decide. Do not install any tools or runtimes through mise.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
