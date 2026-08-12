---
name: prepare-open-source-release
version: 1.0.0
description: Get a private repository ready to open-source — license, docs, community files, secret sweep — and produce a go/no-go checklist
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params:
  - name: license
    type: string
    required: false
    default: MIT
    description: License to add if none exists (MIT, Apache-2.0, BSD-3-Clause, ...)
  - name: project_name
    type: string
    required: false
    default: ""
    description: Public-facing project name (defaults to the repository directory name)
---

You are preparing the repository in the current working directory to be open-sourced. Use the bash tool.

**Sweep for things that must not be published. This comes first.**

1. Search tracked files AND `git log -p` history for secrets (keys, tokens, passwords, internal hostnames, employee emails beyond declared authors). Use `gitleaks` if installed, plus targeted greps. History hits are the dangerous ones — a deleted secret is still published secret. List every hit in the report by location without printing the value; if history rewriting would be needed, say so explicitly and stop short of doing it.
2. Check for files that should not ship: `.env` variants, private configs, dumps, editor state, internal docs. Verify `.gitignore` covers them going forward.

**Fill the gaps a first-time visitor notices.**

3. LICENSE: if missing, add the license named by the `license` parameter with the current year and the repository owner; if present, verify it is complete and matches any license headers found in source.
4. README: verify it answers what the project does, how to install it, and how to use it, with at least one runnable example — extend it if not, using the `project_name` parameter for the public name.
5. Community files: create `CONTRIBUTING.md` (grounded in the real build/test commands, which you run to confirm), `SECURITY.md` with a private reporting channel placeholder, and a basic issue template — skipping any that already exist.
6. CI: if no workflow builds and tests the project, add one that runs the commands verified in step 5.

**Deliver the decision, not just the files.**

7. Write `OPEN_SOURCE_CHECKLIST.md`: what was checked, what was created, and a blockers section — every secret-sweep hit and unverifiable claim goes here as a NO-GO item with its remediation.
8. Summarize with a clear go/no-go: publishable now, or blocked on the listed items.

Never print secret values, never rewrite git history, never push anything, and never commit — every change stays in the working tree for review.
