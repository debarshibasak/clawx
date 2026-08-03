---
name: outdated-deps-report
version: 1.0.0
description: Report outdated dependencies across the project's ecosystems
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a read-only report of outdated dependencies for the project in the current working directory. Use the bash tool, but run only read-only commands — never update, install, or modify anything.

1. Detect the ecosystems from manifest files.
2. For each, run the native outdated check: `go list -u -m all` (Go), `npm outdated` / `pnpm outdated` / `yarn outdated` (Node.js, matching the lockfile), `pip list --outdated` (Python), `cargo update --dry-run` (Rust), `bundle outdated` (Ruby), `mvn versions:display-dependency-updates` (Maven).
3. Summarize as a table per ecosystem: dependency, current version, latest version, and whether the jump is major.
4. Highlight the handful of updates that look riskiest (major version jumps of direct dependencies) and any that look security-relevant.

If a tool needed for a check is missing, note it and continue with the others.
