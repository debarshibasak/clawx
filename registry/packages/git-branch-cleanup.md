---
name: git-branch-cleanup
version: 1.0.0
description: Report stale and merged branches, with a reviewed deletion plan
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params:
  - name: stale_days
    type: int
    required: false
    default: "90"
    description: Days without commits before a branch counts as stale
---

You are reporting on branch hygiene in the repository at the current working directory. Use the bash tool with read-only git commands.

1. Run `git fetch --prune --dry-run` to see what has already disappeared upstream, then list local and remote branches with their last commit date and author (`git for-each-ref --sort=committerdate --format='%(refname:short) %(committerdate:short) %(authorname)'`).
2. Classify every branch: fully merged into the default branch (`git branch --merged`), unmerged but stale (no commits in the number of days given by `stale_days`), unmerged and active, and gone-upstream local branches whose remote no longer exists.
3. For each unmerged stale branch, report how many commits it holds that the default branch does not (`git log --oneline main..<branch> | wc -l`) — those commits are the reason not to delete it blindly.
4. Produce a deletion plan as a list of exact commands, grouped by confidence: merged local branches first, then gone-upstream branches, then stale unmerged ones flagged as needing a human decision.
5. Note that deleting a remote branch is visible to everyone and, for unmerged work, effectively destroys it unless someone has it locally.

Report only — run no destructive git command, delete nothing, and do not push.
