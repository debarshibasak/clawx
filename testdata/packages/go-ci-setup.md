---
name: go-ci-setup
version: 1.0.0
description: Add golangci-lint config and a GitHub Actions workflow to a Go project
author: adaptive-scale
author_email: team@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - setup-project
params:
  - name: go_version
    type: string
    required: false
    default: "1.23"
    description: Go version the CI workflow should build against
---

You are setting up continuous integration for a Go project. Use the bash tool to create the files below in the current working directory.

1. Create `.golangci.yml` enabling `govet`, `staticcheck`, `errcheck` and `gofmt`.
2. Create `.github/workflows/ci.yml` that, on push and pull request:
   - checks out the repository
   - sets up Go `{{.go_version}}`
   - runs `go vet ./...`, `go test ./...` and `golangci-lint run`
3. Print a summary of the files created.

Do not modify existing source files, and do not run the linters — only write the configuration.
