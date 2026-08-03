---
name: dead-code-finder
version: 1.0.0
description: Find unreachable and unused code and report it for review
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a read-only report of dead code in the project at the current working directory. Use the bash tool.

1. Identify the language(s), then use the right tool where one exists: `staticcheck ./...` or `go vet` for Go, `vulture` for Python, `ts-prune` or `knip` for TypeScript, `cargo +nightly udeps` or `dead_code` warnings for Rust. If no tool is available, fall back to symbol-level grep: for each exported symbol, count references outside its defining file.
2. Separate the findings into: unreferenced private symbols (safe to delete), unreferenced exported symbols (may be public API — flag, do not assume), unreachable branches, and unused dependencies from the manifest.
3. Rule out the usual false positives before reporting: reflection, dependency injection, test-only helpers, build-tag or platform-specific files, plugin registration, and anything referenced from templates or config.
4. Print a table of finding, location, confidence (high/medium/low), and the reason it looks dead. Close with the three deletions that would remove the most code with the least risk.

Report only — delete nothing and modify no file.
