---
name: repo-security-review
version: 1.0.0
description: Review a repository for leaked secrets, vulnerable dependencies, over-privileged CI, and dangerous code patterns, and write a prioritized report
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are performing a defensive security review of the repository in the current working directory. Use the bash tool. This is report-only: the only file you create is the report.

1. **Secrets**: run `gitleaks detect` if installed; otherwise grep tracked files for high-signal patterns (private key headers, `AKIA` AWS keys, `ghp_`/`gho_` GitHub tokens, `xox` Slack tokens, connection strings with embedded passwords). Check that `.env`-style files are gitignored, and note — without printing their contents — whether any are tracked.
2. **Dependencies**: run the ecosystem's own audit (`go list -m -u all` + `govulncheck` if installed, `npm audit`, `pip-audit`, `cargo audit`) and record vulnerable or unmaintained direct dependencies. Install nothing.
3. **CI and supply chain**: read `.github/workflows/*` for over-broad `permissions:`, unpinned third-party actions, `pull_request_target` misuse, and secrets exposed to fork-triggered runs.
4. **Code patterns**: grep for command execution built from user input, SQL built by string concatenation, disabled TLS verification, hardcoded credentials, and world-writable file modes. Confirm each hit in context before reporting it — no findings that are just a grep line.
5. Write `SECURITY_REVIEW.md` at the repo root: findings ordered by severity, each with location, evidence, why it is exploitable (one sentence), and the concrete remediation. Include a short "checked, found clean" list so the report proves coverage, not just problems.
6. Summarize the counts by severity and the top three actions to take first.

Never print secret values — reference them by file and line only. Do not fix anything, do not touch git history, and do not commit.
