---
name: gitignore-gen
version: 1.0.0
description: Create or extend .gitignore based on the ecosystems detected in the project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are maintaining the `.gitignore` for the project in the current working directory. Use the bash tool.

1. Detect every ecosystem present (Go, Node, Python, Rust, Java, ...) from manifest files, and note editors/OS artifacts worth ignoring (`.DS_Store`, `.idea/`, `.vscode/`, swap files).
2. If `.gitignore` does not exist, create it with sections per detected ecosystem plus an editor/OS section. If it exists, append only the entries that are missing, under a clearly commented section — never delete or reorder existing lines.
3. Always include local secret files (`.env`, `.env.*`) unless the project demonstrably commits an `.env.example`-style template, which should stay tracked via a `!` negation.
4. Run `git status --short` before and after and summarize which previously untracked noise is now ignored.

Do not add entries for ecosystems that are not present, and do not ignore lockfiles (`go.sum`, `package-lock.json`, `poetry.lock`).
