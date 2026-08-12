---
name: install-mockgen
version: 1.0.0
description: Install mockgen for generating Go mocks from interfaces
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-golang
provides:
  - mockgen
params: []
---

You are installing mockgen using the Go toolchain. Use the bash tool.

1. Check whether mockgen is already installed by running `mockgen --version`. If that succeeds, report the installed version and stop.
2. Confirm the Go toolchain works with `go version` — this package depends on `install-golang`, so it should already be present. If it is not, stop and report.
3. Run `go install go.uber.org/mock/mockgen@latest`.
4. Check whether `$(go env GOPATH)/bin` is on the PATH. If it is not, tell the user to add it (do not edit their dotfiles) and use the binary's full path for the verification step.
5. Verify with `mockgen --version` and report the installed version.

If `go install` fails, report the compiler or network error output and stop.
