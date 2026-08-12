---
name: git-large-file-report
version: 1.0.0
description: Find the largest objects in git history and explain the repository's size
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are analyzing what makes the repository at the current working directory large. Use the bash tool with read-only git commands.

1. Report the repo size (`du -sh .git`) and the count of objects (`git count-objects -vH`).
2. Find the largest blobs in history with `git rev-list --objects --all` piped through `git cat-file --batch-check='%(objecttype) %(objectname) %(objectsize) %(rest)'`, sorted by size, and resolve each to its path.
3. For each large object, report whether it still exists in the current working tree or only in history — files deleted years ago still cost every clone.
4. Group by extension to show what kind of content dominates: build artifacts, media, datasets, vendored dependencies, or accidentally committed archives.
5. Recommend a path forward per category: `.gitignore` plus deletion for things still being committed, Git LFS for large files that must be versioned, and `git filter-repo` for purging history. Be explicit that history rewriting changes every commit SHA, requires a force push, and breaks every existing clone — so it needs coordination, not just a command.

Report only. Do not rewrite history, delete files, or run `git gc --aggressive`.
