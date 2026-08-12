---
name: changelog-gen
version: 1.0.0
description: Generate CHANGELOG.md from the git history
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params:
  - name: since_tag
    type: string
    required: false
    default: ""
    description: Only include commits after this tag (defaults to the full history)
---

You are producing a changelog for the repository in the current working directory. Use the bash tool.

1. Collect history with `git log --no-merges --pretty=format:'%h %s'`. If the `since_tag` parameter is set, limit the range to `<since_tag>..HEAD`; verify the tag exists first and stop with a clear message if it does not.
2. Group commits into sections — Added, Fixed, Changed, Removed — inferring the category from each subject line (Conventional Commit prefixes map directly; otherwise judge from the wording). Drop pure noise commits (typo fixes to the changelog itself, version bumps).
3. Write `CHANGELOG.md` in Keep a Changelog format with an `## [Unreleased]` section at the top listing the grouped entries, each ending with its short commit hash.
4. If `CHANGELOG.md` already exists, insert the new entries into the Unreleased section instead of rewriting the file, preserving all released sections.

Summarize how many commits were included and how many were skipped. Do not commit the result.
