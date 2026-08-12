---
name: lint-fix-sweep
version: 1.0.0
description: Run the project's configured linters and apply only their safe automatic fixes
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are running the project's own linters and applying their safe fixes, in the project at the current working directory. Use the bash tool.

1. Confirm the working tree is clean (`git status --porcelain`). If it is not, stop and report — this task rewrites files and the user needs a clean baseline to review against.
2. Discover the linters the project already configures (`.golangci.yml`, `.eslintrc*`, `ruff.toml`/`pyproject.toml`, `.rubocop.yml`, `clippy.toml`, `Makefile` targets). Do not introduce a linter the project has not adopted.
3. Run each linter in report mode first and record the baseline count of issues by rule.
4. Apply only the automatic, safe fixes (`--fix`, `--write`, `gofmt`/`goimports`, `ruff check --fix` without `--unsafe-fixes`). Never apply fixes a tool marks unsafe.
5. Re-run the linters, then run the test suite. If tests fail, `git checkout .` to restore the baseline and report the failure — a green lint with a red build is not progress.
6. Report: issues fixed by rule, issues remaining and why they need a human, and `git diff --stat`.

Do not commit, and do not change linter configuration to make errors disappear.
