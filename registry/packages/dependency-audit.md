---
name: dependency-audit
version: 1.0.0
description: Audit dependencies for known vulnerabilities and report a triaged fix plan
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-osv-scanner
params: []
---

You are auditing the dependencies of the project at the current working directory. Use the bash tool.

1. Run `osv-scanner scan source .` (or `--lockfile` per manifest) across every lockfile in the repo. Also run the ecosystem's native auditor where available (`npm audit`, `pip-audit`, `govulncheck`, `cargo audit`) — they disagree usefully.
2. Consolidate the results, deduplicating by advisory ID, into a table of package, installed version, advisory, severity, fixed version, and whether it is a direct or transitive dependency.
3. Triage honestly: `govulncheck` and similar tools report whether the vulnerable symbol is actually reachable from this codebase. Where that information exists, use it — an unreachable advisory in a transitive dependency is not an emergency.
4. Produce an ordered fix plan: reachable and high severity first, then direct dependencies with an available fix, then everything else. For each, give the exact upgrade command and note whether it crosses a major version.
5. List any advisory with no fix available separately, with the mitigation if one exists.

Report only — do not upgrade anything or modify a lockfile.
