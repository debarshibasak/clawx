---
name: shell-startup-audit
version: 1.0.0
description: Profile shell startup time and identify slow rc-file sections
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are profiling the user's interactive shell startup. Use the bash tool with read-only commands — do not edit any rc files.

1. Identify the login shell from `$SHELL` and locate its rc files (`.zshrc`/`.zprofile` for zsh, `.bashrc`/`.bash_profile` for bash).
2. Measure cold start: run `time $SHELL -i -c exit` five times and report the median.
3. Read the rc files and identify the constructs that usually dominate startup: version-manager init lines (nvm, pyenv, rbenv), `eval "$(...)"` blocks, completion loading, and anything doing network I/O.
4. If the median exceeds ~300ms, attribute the time by re-running with sections progressively commented out **in a copied temp file** executed via `$SHELL -i -c exit` with `ZDOTDIR`/`--rcfile` pointed at the copy — never modify the real rc files.
5. Report a ranked list of slow sections with the exact lazy-loading fix for each, as suggestions only.
