---
name: complexity-report
version: 1.0.0
description: Report the most complex functions in the codebase and why they are hard to change
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are producing a read-only complexity report for the project at the current working directory. Use the bash tool.

1. Measure with a tool where one exists: `gocyclo`/`gocognit` for Go, `radon cc` for Python, `eslint` complexity rules or `plato` for JavaScript/TypeScript, `lizard` as a language-agnostic fallback. If none is installed, approximate by counting branch keywords (`if`, `for`, `case`, `&&`, `||`, `catch`) per function.
2. Rank the top 20 functions by complexity, with file, line, function name, score, and length in lines.
3. Cross-reference churn: run `git log --since=1.year --format=%H -- <file>` for each hot file. A complex function that changes often is a real problem; a complex function nobody has touched in three years usually is not.
4. Read the top five and describe, in a sentence each, what actually makes them hard — nested conditionals, mixed responsibilities, long parameter lists, or unclear state — and the smallest change that would help.

Report only — refactor nothing.
