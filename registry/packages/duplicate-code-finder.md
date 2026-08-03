---
name: duplicate-code-finder
version: 1.0.0
description: Find duplicated code blocks and report consolidation candidates
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a read-only report of duplicated code in the project at the current working directory. Use the bash tool.

1. Use a clone detector if one is available (`jscpd` via npx, `pmd cpd`, `dupl` for Go); otherwise find candidates by searching for repeated function bodies and near-identical blocks of 8 or more lines across the tracked files.
2. Ignore what is legitimately repetitive: generated code, vendored directories, lockfiles, test fixtures, and boilerplate the language requires.
3. Group the findings into clusters, each with the locations, the number of duplicated lines, and how similar the copies are (identical vs. same shape with different names or types).
4. For the top clusters, say what the extracted abstraction would look like and, honestly, whether it is worth it — two similar blocks that change for different reasons should stay separate.

Report only — do not refactor anything.
