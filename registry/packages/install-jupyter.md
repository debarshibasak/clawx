---
name: install-jupyter
version: 1.0.0
description: Install JupyterLab via pipx
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - jupyter
params: []
---

You are installing JupyterLab, the notebook environment on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `jupyter --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install jupyterlab`.
   - Linux: `pipx install jupyterlab`.
   - Any other platform: stop and report that this package does not support it.
4. Run `jupyter --version` again to confirm the installation succeeded and report the installed version.

Do not start a notebook server — report the `jupyter lab` command the user can run themselves.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
