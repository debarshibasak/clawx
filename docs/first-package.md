# Create your first Clawx package in five minutes

A package is one markdown file. You don't need to read any Go, and you don't
need to understand the codebase — this page is the entire process.

## 1. Copy the template

Create `my-packages/git-branch-report.md`:

```markdown
---
name: git-branch-report
version: 1.0.0
description: Report stale and merged branches in the current repository
author: your-github-handle
allowed_tools:
  - bash
params:
  - name: stale_days
    type: int
    required: false
    default: "30"
    description: Days without commits before a branch counts as stale
---

You are auditing the git branches of the repository in the current working
directory. Use the bash tool. This is report-only: change nothing.

1. Confirm this is a git repository (`git rev-parse --git-dir`); stop and
   report if not.
2. List local branches with their last-commit date and whether they are merged
   into the default branch.
3. Classify: merged (safe to delete), stale (no commits in `stale_days` days),
   active.
4. Print a table of the result and the exact `git branch -d` commands the user
   could run — but do not run them.

Never delete branches, never touch remotes, never commit.
```

## 2. Change the name and the instructions

The front matter is metadata; the body is a **system prompt** an agent will
execute with real tool access. The packages people trust share four habits:

- Numbered steps with explicit stop conditions ("if X, stop and report").
- Report-only by default; changes gated behind a parameter.
- A closing paragraph of nevers ("never delete", "never commit", "never
  print secrets").
- Only the tools the steps actually need in `allowed_tools`.

## 3. Test it locally

Serve your directory as a registry and run the package through the real
pipeline — checksum verification, approval prompt, execution, log:

```sh
clawx server --dir ./my-packages --port 8080     # terminal 1

clawx add http://localhost:8080 --server         # terminal 2
clawx run git-branch-report
```

The server builds the index (with SHA256 hashes) on every request, so editing
the file and re-running `clawx run` picks up your changes immediately.

Worth trying while you iterate:

```sh
clawx info git-branch-report          # tool-less agent summary of your package
clawx run git-branch-report -p stale_days=7
CLAWX_VERBOSE=1 clawx run git-branch-report   # watch every tool call
```

## 4. What a run looks like

Transcript from a real session (a `go-modernize` run, trimmed):

```
$ clawx run go-modernize

────────────────────────────────────────────────────
  CLAWX INSTALL APPROVAL
────────────────────────────────────────────────────

  Package:     go-modernize
  Version:     1.0.0

  SHA256 Verification:
    [OK] 1288a61b266af1ee...

  Parameters:
    [*] apply                = false

  Allowed Tools:
    [*] bash

  This package will run under the claude CLI using the tools listed above.

Proceed with installation? [Y/n]: y

Running go-modernize with claude...

⠹ claude · 42s · 7 tool calls · Bash: go vet ./... && gofmt -l .

────────────────────────────────────────
Package: go-modernize 1.0.0
Duration: 69.6s
Exit code: 0

$ clawx history --limit 1
TIMESTAMP            PACKAGE       VERSION  EXIT  DURATION
2026-08-04 11:25:02  go-modernize  1.0.0    0     69.6s
```

## 5. Submit it

To get your package into the built-in registry:

1. Fork [debarshibasak/clawx](https://github.com/debarshibasak/clawx) and copy
   your file into `registry/packages/`.
2. Regenerate the index — **installs fail SHA verification without this**:

   ```sh
   go run ./registry/genindex
   ```

3. Open a PR containing your package file and the regenerated
   `registry/index.yaml`. The PR template has a short package checklist;
   CI verifies the index is in sync.

That's it. If you'd rather keep packages private, point `clawx add` at your own
git repo or server — any repo with `*.md` packages works as a registry.
