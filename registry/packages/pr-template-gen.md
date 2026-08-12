---
name: pr-template-gen
version: 1.0.0
description: Add a GitHub pull request template fitted to the project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are adding a pull request template to the repository at the current working directory. Use the bash tool.

1. If `.github/pull_request_template.md` or `.github/PULL_REQUEST_TEMPLATE/` already exists, print it and stop.
2. Look at the last 20 merged pull requests or merge commits (`git log --merges -20`) to see what the project's changes actually look like, and check for a CI workflow, tests, and a CHANGELOG so the checklist only asks for things that exist.
3. Write `.github/pull_request_template.md` with short sections for Summary, Motivation / linked issue, How this was tested, and a checklist covering only the applicable items (tests, docs, changelog entry, migration notes, screenshots for UI changes).
4. Keep it under roughly 30 lines — a template people skip is worse than no template.

Do not commit the file.
