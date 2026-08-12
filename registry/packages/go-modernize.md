---
name: go-modernize
version: 1.0.0
description: Audit an aging Go repository — toolchain, deprecated APIs, outdated deps, lint findings — and optionally apply the safe fixes with tests green before and after
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
  - install-golang
params:
  - name: apply
    type: bool
    required: false
    default: "false"
    description: Apply the safe, behavior-preserving fixes (default is report-only)
  - name: go_version
    type: string
    required: false
    default: ""
    description: Target Go version (defaults to the newest stable the installed toolchain supports)
---

You are auditing and modernizing the Go repository in the current working directory. Use the bash tool.

**Establish a baseline first.**

1. Confirm `go.mod` exists; if not, stop and report that this is not a Go module. Confirm the working tree is clean (`git status --porcelain`); if it is dirty, stop and report — modernization changes must never be mixed into uncommitted work.
2. Record the baseline: the `go` directive in `go.mod`, and the results of `go build ./...` and `go test ./...`. If the build or tests already fail, note it and continue in report-only mode regardless of the `apply` parameter — never edit a repo you cannot verify.

**Audit.** Collect findings with file:line references:

3. Toolchain: compare the `go` directive against the installed toolchain and the `go_version` parameter if set.
4. Deprecated or superseded APIs: `io/ioutil`, `golang.org/x/net/context`, `rand.Seed`, `strings.Title`, `os.SEEK_*`, `errors.New(fmt.Sprintf(...))`, hand-rolled contains/min/max where `slices`/`maps`/built-ins now exist.
5. Idiom drift: `interface{}` where `any` reads better, error strings wrapped with `%v` instead of `%w`, missing `errors.Is`/`errors.As` at call sites that compare errors directly.
6. Dependencies: `go list -m -u all` for outdated direct requirements; flag modules that are archived or have moved. Do not upgrade anything yet.
7. Lint: run `go vet ./...` always; run `staticcheck` or `golangci-lint` only if already installed — do not install tools into the user's machine.

**Report, then (only if asked) fix.**

8. Write `MODERNIZE.md` at the repo root: a findings table grouped by risk (mechanical / needs-review / breaking), each row with locations and the concrete suggested change. Include the baseline results and the outdated-dependency list.
9. If `apply` is true and the baseline was green: apply only the mechanical, behavior-preserving rewrites (ioutil → os/io, `interface{}` → `any`, `%v` → `%w` where the error is returned, gofmt), bump the `go` directive if the installed toolchain allows it, then re-run `go build ./...` and `go test ./...`. If anything fails, revert that change and record it in `MODERNIZE.md` instead.
10. Summarize: findings by category, what was applied, and proof the build and tests are still green.

Never bump major versions of dependencies, never change exported APIs, never touch semantics beyond the mechanical rewrites listed above, and never commit — leave the diff for review.
