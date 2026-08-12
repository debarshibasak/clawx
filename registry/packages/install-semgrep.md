---
name: install-semgrep
version: 1.0.0
description: Install Semgrep for static analysis and security scanning
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - semgrep
params: []
---

You are installing Semgrep, a static analysis tool for finding bugs and security issues on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `semgrep --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install semgrep` (or `pipx install semgrep`).
   - Linux: `pipx install semgrep`.
   - Any other platform: stop and report that this package does not support it.
4. Run `semgrep --version` again to confirm the installation succeeded and report the installed version.

Do not scan any code as part of this install, and do not log in to Semgrep AppSec Platform.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
