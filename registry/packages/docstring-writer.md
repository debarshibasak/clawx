---
name: docstring-writer
version: 1.0.0
description: Add missing docstrings or doc comments to a package, in the language's idiom
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params:
  - name: target
    type: string
    required: false
    default: "."
    description: Path to the package or directory to document
---

You are documenting the exported API of the path given by the `target` parameter, in the project at the current working directory. Use the bash tool.

1. Confirm the target path exists and identify the language, then find every exported/public symbol (functions, types, methods, classes, constants) that has no doc comment.
2. Read each symbol's implementation before writing anything. A docstring that restates the name is noise; describe what the caller needs to know — what it does, what the parameters mean when it is not obvious, what it returns, what it errors or raises on, and any side effect or concurrency constraint.
3. Write the comments in the language's idiom: Go doc comments beginning with the symbol name, PEP 257 docstrings for Python, JSDoc/TSDoc for JavaScript and TypeScript, rustdoc `///` for Rust.
4. Change nothing but comments — no renames, no signature changes, no reordering.
5. Build or type-check the package afterwards to confirm nothing broke, then show `git diff --stat` and list any symbol you deliberately left undocumented and why.

Do not touch symbols that already have documentation, and do not commit.
