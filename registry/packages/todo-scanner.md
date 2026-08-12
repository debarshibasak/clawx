---
name: todo-scanner
version: 1.0.0
description: Scan the codebase for TODO, FIXME, and HACK comments and summarize them
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are producing a read-only inventory of deferred-work markers in the repository at the current working directory. Use the bash tool with read-only commands.

1. Search tracked files for `TODO`, `FIXME`, `HACK`, and `XXX` markers (prefer `git grep -nE` to respect the repo; fall back to `grep -rn` excluding vendored and build directories).
2. For each hit, capture file, line, and the comment text; where the marker includes an author or ticket reference, keep it.
3. Group the findings by directory and print a table (marker, location, text), then a per-marker-type count.
4. Close with the three markers that look most consequential (e.g. correctness or security related) and why.

Modify nothing — this is a reporting task only.
