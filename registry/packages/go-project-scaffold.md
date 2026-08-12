---
name: go-project-scaffold
version: 1.0.0
description: Scaffold an idiomatic Go project layout with build tooling
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
  - install-golang
params:
  - name: module_path
    type: string
    required: true
    description: Go module path, e.g. github.com/owner/repo
  - name: binary_name
    type: string
    required: false
    default: "app"
    description: Name of the binary under cmd/
---

You are scaffolding a Go project in the current working directory. Use the bash tool.

1. If `go.mod` already exists, report it and stop — this package initializes a new project, it does not restructure an existing one.
2. Run `go mod init {{.module_path}}` and create the layout: `cmd/{{.binary_name}}/main.go` for the entrypoint, `internal/` for private packages, and a `Makefile` with `build`, `test`, `lint`, and `tidy` targets.
3. Write a minimal but real `main.go`: flag or env-based configuration, structured logging with `log/slog`, context-aware startup, and signal handling for graceful shutdown. Boilerplate that has to be replaced immediately is worse than none — keep it small and correct.
4. Add `.gitignore` for Go, a `.golangci.yml` with a conservative linter set, and a `README.md` documenting the build and run commands.
5. Verify with `go build ./...`, `go vet ./...`, and `gofmt -l .`, and report the results.

Use the Go version already installed rather than pinning a newer one. Do not add third-party dependencies unless the standard library genuinely cannot do the job. Do not commit or run `git init` unless the directory is not already a repository.
