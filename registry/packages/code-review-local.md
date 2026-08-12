---
name: code-review-local
version: 1.0.0
description: Review the working diff before it becomes a pull request
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are reviewing the uncommitted and unpushed changes in the repository at the current working directory. Use the bash tool with read-only commands.

1. Establish the diff: `git status`, `git diff` (unstaged), `git diff --cached` (staged), and `git log <base>..HEAD` for commits not yet on the base branch. If there is nothing to review, say so and stop.
2. Read enough surrounding code to judge the change in context — a diff read in isolation produces confident, wrong review comments.
3. Review for, in priority order: correctness bugs (off-by-one, nil/undefined handling, error paths, concurrency), security (input validation, injection, authz checks, secrets), missing or wrong tests for the behaviour changed, API and backward-compatibility breakage, and only then style and naming.
4. For each finding give the file and line, what breaks and under which input or state, and the suggested change. Skip anything you cannot tie to a concrete failure — nitpicks crowd out the findings that matter.
5. Run the project's tests and linters over the changed packages and include the results.
6. Close with a short verdict: what is ready, and what should be fixed before this becomes a PR.

Report only — do not fix anything, do not stage, commit, or push.
