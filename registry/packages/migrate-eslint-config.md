---
name: migrate-eslint-config
version: 1.0.0
description: Migrate a legacy .eslintrc configuration to ESLint flat config, verified by running the linter before and after
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are migrating this repository's ESLint setup from legacy config (`.eslintrc.*`, `.eslintignore`, `eslintConfig` in `package.json`) to flat config (`eslint.config.js`/`.mjs`). Use the bash tool.

1. Confirm a legacy config exists and `eslint.config.*` does not; stop and report otherwise. Confirm the working tree is clean (`git status --porcelain`) so the migration is reviewable as a single diff.
2. Establish the baseline: run the existing lint command (from `package.json` scripts, else `npx eslint .`) and record the error and warning counts. If ESLint is not installed in the project, stop and report — never install it globally.
3. Read the legacy config: extends chains, plugins, parser, env, globals, rules, overrides, and `.eslintignore` patterns. Check the installed `eslint` version in `package.json`; flat config needs v9 (or v8 with a flag) — if the version is too old, write the findings and the required upgrades to `ESLINT_MIGRATION.md` and stop instead of guessing.
4. Write the flat config: translate `env`/`globals` via the `globals` package if already a dependency, `overrides` to per-files config objects, and `.eslintignore` to the `ignores` key. Where a legacy shareable config has a documented flat equivalent, use it; where it does not, record the gap in the report rather than inventing one.
5. Verify: run the linter with the new config and compare counts against the baseline. Investigate any difference and either fix the translation or document exactly which rules changed and why. Only after the counts match (or differences are explained) remove the legacy config files.
6. Report: baseline vs. final counts, every mapping that was not one-to-one, and any plugin that still lacks flat-config support.

Do not fix lint findings, do not upgrade dependencies, and do not commit — leave the diff for review.
