---
name: install-air
version: 1.0.0
description: Install Air for live-reloading Go applications during development
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-golang
provides:
  - air
params: []
---

You are installing Air using the Go toolchain. Use the bash tool.

1. Check whether Air is already installed by running `air -v`. If that succeeds, report the installed version and stop.
2. Confirm the Go toolchain works with `go version` — this package depends on `install-golang`, so it should already be present. If it is not, stop and report.
3. Run `go install github.com/air-verse/air@latest`.
4. Check whether `$(go env GOPATH)/bin` is on the PATH. If it is not, tell the user to add it (do not edit their dotfiles) and use the binary's full path for the verification step.
5. Verify with `air -v` and report the installed version.

If `go install` fails, report the compiler or network error output and stop.
