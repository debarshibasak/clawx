---
name: semver-advisor
version: 1.0.0
description: Determine the correct next semantic version from the changes since the last release
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are determining the next version for the project at the current working directory. Use the bash tool with read-only commands.

1. Find the current version: the latest tag (`git describe --tags --abbrev=0`), and any version recorded in a manifest (`package.json`, `Cargo.toml`, `pyproject.toml`, `version.go`). Report a mismatch between them — that is a finding in itself.
2. Collect everything since that tag: commits, merged PRs, and the diff.
3. Classify the changes by their effect on consumers, reading the diff rather than trusting commit prefixes:
   - **major** — removed or renamed exported symbols, changed function signatures, changed default behaviour, removed CLI flags or endpoints, changed response shapes, migrations that are not backward compatible;
   - **minor** — new exported symbols, new endpoints, new optional configuration;
   - **patch** — fixes and internals with no visible surface change.
4. Recommend the next version with the specific changes that justify the bump, listing every breaking change individually — those are what the release notes must lead with.
5. If the project is pre-1.0, say how that changes the convention, and if any manifest needs the version updated, list the files and lines.

Report only — do not edit version files, create a tag, or push.
