---
name: issue-template-gen
version: 1.0.0
description: Add GitHub issue forms for bug reports and feature requests
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding GitHub issue templates to the repository at the current working directory. Use the bash tool.

1. If `.github/ISSUE_TEMPLATE/` already exists, list its contents and stop.
2. Read the README and any docs to learn what the project is, which versions it supports, and how users typically run it — the bug form should ask for the details that actually help.
3. Create `.github/ISSUE_TEMPLATE/` containing:
   - `bug_report.yml` — a GitHub issue form with fields for a summary, reproduction steps, expected vs. actual behaviour, version, and environment, marking the reproduction and version fields required;
   - `feature_request.yml` — problem statement, proposed solution, alternatives considered;
   - `config.yml` — `blank_issues_enabled: false` plus a contact link to Discussions or the project's support channel if one exists.
4. Validate the YAML parses and report the fields each form asks for.

Do not commit the files and do not touch existing issues or labels.
