---
name: install-sqlc
version: 1.0.0
description: Install sqlc for generating type-safe Go from SQL
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-golang
provides:
  - sqlc
params: []
---

You are installing sqlc using the Go toolchain. Use the bash tool.

1. Check whether sqlc is already installed by running `sqlc version`. If that succeeds, report the installed version and stop.
2. Confirm the Go toolchain works with `go version` — this package depends on `install-golang`, so it should already be present. If it is not, stop and report.
3. Run `go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`.
4. Check whether `$(go env GOPATH)/bin` is on the PATH. If it is not, tell the user to add it (do not edit their dotfiles) and use the binary's full path for the verification step.
5. Verify with `sqlc version` and report the installed version.

If `go install` fails, report the compiler or network error output and stop.
