---
name: install-golangci-lint
version: 1.0.0
description: Install golangci-lint, the Go meta-linter
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-golang
provides:
  - golangci-lint
params: []
---

You are installing golangci-lint on the user's machine. Use the bash tool.

1. Check whether golangci-lint is already installed by running `golangci-lint --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install golangci-lint`.
3. Otherwise use the official installer: `curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(go env GOPATH)/bin`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   The install target is `$(go env GOPATH)/bin`, so the Go toolchain must be present (it is declared as a dependency).
5. Verify with `golangci-lint --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
