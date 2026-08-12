---
name: install-mkdocs
version: 1.0.0
description: Install MkDocs and the Material theme via pipx
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-pipx
provides:
  - mkdocs
params: []
---

You are installing MkDocs with the Material theme, a documentation site generator on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `mkdocs --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `pipx install mkdocs` followed by `pipx inject mkdocs mkdocs-material`.
   - Linux: `pipx install mkdocs` followed by `pipx inject mkdocs mkdocs-material`.
   - Any other platform: stop and report that this package does not support it.
4. Run `mkdocs --version` again to confirm the installation succeeded and report the installed version.

Do not scaffold a docs site here — that is what the project's own docs task is for.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
