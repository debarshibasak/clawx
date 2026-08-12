---
name: secret-scanner
version: 1.0.0
description: Scan the working tree and git history for committed secrets
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
  - install-gitleaks
params: []
---

You are scanning the repository at the current working directory for committed secrets. Use the bash tool.

1. Scan the working tree with `gitleaks detect --no-git` and the full history with `gitleaks detect` (history matters — a secret deleted in a later commit is still exposed).
2. Independently grep for what the rules miss: `.env` files tracked by git, private key blocks (`BEGIN * PRIVATE KEY`), long high-entropy strings in config, cloud credential filenames, and connection strings with inline passwords.
3. For every finding report the file, line, commit, and **the kind of secret** — never the secret value itself. Truncate or mask anything that looks live.
4. Triage each: real credential, test fixture, example placeholder, or false positive. Say which, and why.
5. For confirmed live secrets, state clearly that the first step is rotating the credential at its source — removing it from history does not un-expose it — and only then rewriting history with `git filter-repo`.

Report only. Do not rewrite history, do not delete files, and never print a secret value into the report or a log.
