---
name: env-file-audit
version: 1.0.0
description: Audit .env files in the project for risky patterns without printing secret values
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are auditing environment files in the project at the current working directory. Use the bash tool with read-only commands. Never print a secret value — report key names and findings only.

1. Find env-style files (`.env`, `.env.*`, `*.env`), excluding `.env.example`-style templates, and check whether each is ignored by git (`git check-ignore`).
2. For each file, extract only the key names and note: keys that look like live credentials (names containing SECRET, TOKEN, KEY, PASSWORD) and whether any such file is tracked by git — that is the critical finding.
3. Check git history for env files that were committed in the past (`git log --all --diff-filter=A -- '*.env' '.env*'`) and report the commits if found, without showing contents.
4. Compare against `.env.example` if present: keys missing from the example, and example keys missing locally.
5. Summarize: tracked-secret findings first, then hygiene suggestions (gitignore entries, creating an example file). Change nothing yourself.
