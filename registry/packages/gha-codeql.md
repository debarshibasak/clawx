---
name: gha-codeql
version: 1.0.0
description: Add a GitHub Actions workflow running CodeQL code scanning
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding CodeQL code scanning to the repository at the current working directory. Use the bash tool.

1. Confirm this is a git repository with a GitHub remote. If `.github/workflows/codeql.yml` already exists, report it and stop.
2. Detect which languages CodeQL supports here from the files present (for example `go`, `javascript-typescript`, `python`, `java-kotlin`, `ruby`, `csharp`, `cpp`, `swift`) and build the matrix from that list only.
3. Write `.github/workflows/codeql.yml` triggered on `push` to the default branch, on `pull_request`, and on a weekly `schedule`, with a job that sets `permissions: { security-events: write, contents: read, actions: read }`, checks out the code, runs `github/codeql-action/init` with the language matrix, then `github/codeql-action/autobuild` and `github/codeql-action/analyze`.
4. Note in the report that compiled languages sometimes need the autobuild step replaced with the project's real build command, and say which languages in the matrix that applies to.

Do not commit the workflow and do not enable any repository setting through the GitHub API.
