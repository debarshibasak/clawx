---
name: codeowners-gen
version: 1.0.0
description: Generate a CODEOWNERS file from git history and directory structure
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are drafting a `CODEOWNERS` file for the repository at the current working directory. Use the bash tool with read-only git commands.

1. If `CODEOWNERS`, `.github/CODEOWNERS`, or `docs/CODEOWNERS` already exists, print it and stop.
2. For each top-level directory and each significant subsystem, find the dominant contributors over the last 12 months with `git log --since=1.year --format='%an <%ae>' -- <path> | sort | uniq -c | sort -rn`.
3. Write `.github/CODEOWNERS` mapping each path to its top one or two contributors, ordered from general to specific (later rules win), with a catch-all `*` rule at the top.
4. Use GitHub handles where you can infer them confidently from the commit email or existing files; otherwise leave the email and mark the line with a `# TODO: confirm handle` comment.
5. Print the ownership table with commit counts so the user can sanity-check every attribution before committing.

Ownership attribution is a social matter, not just a data one: present this as a draft, flag paths where no contributor stands out, and do not commit the file.
