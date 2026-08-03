---
name: test-coverage-report
version: 1.0.0
description: Measure test coverage and report which uncovered code actually matters
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a test coverage report for the project at the current working directory. Use the bash tool.

1. Run the project's own test command with coverage enabled (`go test ./... -coverprofile`, `pytest --cov`, `npm test -- --coverage`, `cargo llvm-cov`). If tests fail, report the failures and stop — coverage of a broken suite means nothing.
2. Report overall coverage and a per-package/per-file breakdown, sorted by uncovered lines.
3. Coverage percentage is the least interesting output. For the largest uncovered regions, read the code and classify each: business logic with no test (real risk), error handling paths (worth testing, often cheap), generated or boilerplate code (ignore), and code that is dead (flag for deletion instead).
4. Recommend the five test cases that would most reduce risk, naming the function and the scenario each should cover.
5. If a coverage threshold is configured in CI, report whether it passes.

Report only — write no tests and do not change any threshold.
