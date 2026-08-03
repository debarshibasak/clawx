---
name: gha-go-ci
version: 1.0.0
description: Add a GitHub Actions CI workflow for a Go project (build, vet, test)
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a GitHub Actions CI workflow to the Go project at the current working directory. Use the bash tool.

1. Confirm `go.mod` exists; if not, stop and report that this is not a Go project. If `.github/workflows/` already contains a workflow that builds or tests the project, report it and stop.
2. Read the `go` directive from `go.mod` to pick the toolchain version.
3. Write `.github/workflows/ci.yml` triggered on `push` to the default branch and on `pull_request`, with a single job that checks out the code, sets up Go via `actions/setup-go` (with module caching), then runs `go build ./...`, `go vet ./...`, and `go test ./...`.
4. Run those three commands locally right now and report their results, so the user knows whether the first CI run will be green.

Do not commit the workflow; leave it for review.
