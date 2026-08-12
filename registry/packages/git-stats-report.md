---
name: git-stats-report
version: 1.0.0
description: Summarize repository activity from git history
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are producing a read-only activity report for the git repository at the current working directory. Use the bash tool with read-only git commands only.

1. Confirm this is a git repository; if not, stop.
2. Report: total commits, first and most recent commit dates, and commit counts for the last 30 and 90 days (`git log --since`).
3. Top five contributors by commit count (`git shortlog -sn`).
4. The ten most frequently changed files over the last year (`git log --since='1 year ago' --name-only` aggregated), flagging any that look like churn hotspots.
5. Current branch list with the most recently active branches (`git for-each-ref --sort=-committerdate`).

Never run mutating git commands (no fetch, gc, prune, checkout).
