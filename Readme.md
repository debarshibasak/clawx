```
  ██████╗██╗      █████╗ ██╗    ██╗██╗  ██╗
 ██╔════╝██║     ██╔══██╗██║    ██║╚██╗██╔╝
 ██║     ██║     ███████║██║ █╗ ██║ ╚███╔╝
 ██║     ██║     ██╔══██║██║███╗██║ ██╔██╗
 ╚██████╗███████╗██║  ██║╚███╔███╔╝██╔╝ ██╗
  ╚═════╝╚══════╝╚═╝  ╚═╝ ╚══╝╚══╝ ╚═╝  ╚═╝
   ╱╱╱  agent-driven package manager
```

# Clawx

An agent-driven package manager.

A package is a **markdown file with YAML front matter**. Installing one means
fetching it from a registry, verifying its SHA256, showing you an approval
prompt, and then executing it by handing the markdown body to an agent CLI as
its system prompt. There is no code generation and no compilation step — the
install *is* a governed agent invocation, and every one of them is logged.

## Install

Install the latest release with one command (macOS and Linux):

```sh
curl -fsSL https://raw.githubusercontent.com/debarshibasak/clawx/master/install.sh | sh
```

The script detects your platform, verifies the archive against the release's
`checksums.txt`, and installs to `/usr/local/bin` (falling back to
`~/.local/bin`). Pin a version with `CLAWX_VERSION=v0.2.1` or change the
destination with `CLAWX_INSTALL_DIR`. From a checkout, `make install-latest`
runs the same script.

Archives for darwin/linux (amd64, arm64) and windows/amd64 ship with every
release, alongside a `checksums.txt` — grab one manually from the
[releases page](https://github.com/debarshibasak/clawx/releases/latest) if you
prefer.

Or build from source:

```sh
go build -o clawx .      # or: make build
go install .             # or: make install
```

Clawx shells out to an agent CLI, so you need one of `claude`, `codex`,
`opencode`, `gemini` or `agy` on your `PATH`. The default is `claude`; select
another with `CLAWX_PROVIDER`.

## Install clawx with clawx

Already have clawx? It updates itself the way it runs everything else — the
built-in registry ships an `install-clawx` package that fetches the latest
release, verifies its checksum, and installs the binary:

```sh
clawx run install-clawx
```

Like every run, it goes through the approval prompt first, and the execution is
logged to `~/.clawx/execution.log`.

## Quickstart

Clawx ships with a built-in default registry (the [registry/](registry/)
directory of this repo served over GitHub raw), so it works with no setup:

```sh
clawx list                        # browse the catalog
clawx search docker               # find packages by name/description
clawx info gitignore-gen          # what would this package do?
clawx run gitignore-gen           # fetch, verify, approve, execute
clawx rolladice                   # what should I run next?
```

`clawx help` prints the full guide — commands, package format, security model,
environment variables and local state.

## Watching a package run

By default a run prints one live progress line — elapsed time, todo completion
and the current tool call — and stays quiet otherwise:

```
⠹ claude · 12s · todos 1/4 · 3 tool calls · Bash: brew install htop
```

Pass `--verbose` (or set `CLAWX_VERBOSE=1`) to stream the agent's narrative, its
tool calls and its todo list as they happen:

```
$ clawx run install-htop --verbose

I'll start by checking whether htop is already installed.
→ Bash: htop --version
── todos ──
  [x] Check for an existing htop
  [>] Installing htop via Homebrew
  [ ] Verify the installation
```

The agent's final summary is shown only in verbose mode.

## Commands

| Command | Signature | Does |
| --- | --- | --- |
| `add` | `clawx add <url> [--server] [--name] [--ref]` | Register a registry: a git repo (default) or a clawx HTTP server. |
| `list` | `clawx list [--refresh] [--no-pager]` | List packages across every configured registry, paged through `$PAGER` when printed to a terminal. |
| `search` | `clawx search <term> [term...] [--refresh]` | Search packages by name and description; multiple terms must all match. |
| `run` | `clawx run <name>[@version] [-p k=v] [--prompt] [--verbose] [-y]` | Fetch, verify, approve, execute. The critical path. Aliased as `install`. |
| `info` | `clawx info <name> [--no-summary]` | Package metadata, plus a tool-less agent summary of what it would do. |
| `rolladice` | `clawx rolladice [--fast] [--dir] [--no-agent] [--limit]` | Scan your workspace and the registries, recommend what to install next. |
| `uninstall` | `clawx uninstall <name> [-y]` | Drop the install record from local state. |
| `update` | `clawx update [name]` | Re-fetch packages, reinstall when the SHA or version changed. |
| `history` | `clawx history [--limit]` | Replay the NDJSON execution log. |
| `pipeline` | `clawx pipeline <pipeline.yaml> [--dry-run]` | Execute a multi-step pipeline of packages in sequence. `clawx run <file.yaml>` does the same. |
| `server` | `clawx server --dir <path> [--port]` | Run the registry HTTP server. `index.yaml` is built at request time. |

### `clawx rolladice`

Rolls the dice on what to install next. It scans the current directory for
**projects** (ecosystem manifests), **libraries** (parsed out of those
manifests), **containers** (Dockerfile, compose, Kubernetes, Helm,
devcontainer) and **notable files** (CI, IaC, build, test, lint, data, docs) —
then matches all of that against the catalogs served by your registries.

```
  Detected:
    [*] go                 go.mod (github.com/acme/svc)
    [*] dockerfile         Dockerfile
    [*] kubernetes         deploy/app.yaml
    [*] ci:github-actions  .github/workflows/ci.yml

  Roll:

    1. base-setup               v1.0.0     score 72
       Prepare a Go service repository with linting and CI
       - required by installed analytics
       - matches your workspace: go, ci
       clawx run base-setup
```

Ranking is deterministic and runs offline: unmet dependencies of installed
packages outrank packages that build on installed ones, which outrank
workspace-signal and shared-vocabulary matches. The shortlist is then handed to
the agent, which explains the picks — a read-only call with no tools granted.

- `--fast` skips both the workspace walk *and* the agent, ranking purely from
  what you already have installed. It returns in milliseconds.
- `--no-agent` prints the offline shortlist without invoking any agent.

Only manifest files are ever opened. `.env` files and your source files are
recorded by path and never read.

## Package format

YAML front matter delimited by `---`, followed by the markdown body that becomes
the agent's system prompt. Only `name` is required.

```markdown
---
name: setup-project
version: 1.0.0
description: Scaffold a new project directory
author: adaptive-scale
author_email: team@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: project_name
    type: string          # string | int | bool
    required: true
    description: Directory to create
  - name: language
    type: string
    required: false
    default: go
---

You are a project scaffolding assistant. Use the Input Parameters provided to…
```

`depends_on` packages are resolved transitively and installed first,
non-interactively. Fixtures live in [testdata/packages/](testdata/packages/).

## Add a custom registry

- **git** (default) — `clawx add github.com/owner/repo [--ref main]`. The repo
  is cloned under `~/.clawx/cache/repos/` and the index is built from its `*.md`
  files.
- **server** — `clawx add http://host:8080 --server`. Any `clawx server`
  instance, which builds `index.yaml` by scanning its `--dir` at request time.

To try the server flavor against the bundled fixtures:

```sh
./clawx server --dir ./testdata/packages --port 8080   # terminal 1

./clawx add http://localhost:8080 --server             # terminal 2
./clawx list
./clawx run hello-world
```

Indexes are cached on disk with a TTL (default 1h); `--refresh` bypasses it.
Opt out of the built-in default registry with `CLAWX_NO_DEFAULT_REGISTRY=1`.

## Providers

The agent CLI sits behind a `Provider` interface selected by `CLAWX_PROVIDER`.

| Provider | Invocation | `allowed_tools` |
| --- | --- | --- |
| `claude` (default) | `--system-prompt-file <tmp>` | Forwarded as `--allowedTools` — **enforced at the subprocess boundary**. |
| `codex` | `codex exec -`, prompt via stdin | Not forwarded; governed by Codex's own approval/sandbox modes. |
| `opencode` | `opencode run`, prompt via stdin | Not forwarded; governed by OpenCode's own config. |
| `gemini` | system prompt via `GEMINI_SYSTEM_MD=<tmp>`, user prompt via `-p` | Not forwarded; governed by Gemini CLI's approval modes and settings. |
| `agy` | `agy -p <prompt>` (Antigravity CLI; alias: `antigravity`) | Not forwarded; governed by agy's own permission prompts. |

That asymmetry matters when reviewing packages: `allowed_tools` is a real
security boundary only under `claude`. Everywhere else it is disclosure shown in
the approval prompt.

`clawx info` and `clawx rolladice` are the exceptions — both are read-only calls
whose system prompt forbids tool use, and under `claude` no `--allowedTools`
flag is passed at all.

## Environment

| Variable | Effect |
| --- | --- |
| `CLAWX_PROVIDER` | Agent CLI: `claude` (default), `codex`, `opencode`, `gemini`, `agy`. |
| `CLAWX_PROVIDER_BIN` | Absolute path to the agent binary, bypassing `PATH` lookup. |
| `CLAWX_NO_DEFAULT_REGISTRY=1` | Don't inject the built-in default registry. |
| `CLAWX_INSTALL_IDS=1` | Generate and persist a UUID per install. |
| `CLAWX_NO_PAGER=1` | Never page `clawx list` output, even on a terminal. |
| `PAGER` | Pager used by `clawx list` (default: `less -FRX`, then `more`). |

## Local state

Everything persisted lives under `~/.clawx/`:

```
config.json        registries + cache TTL
cache/<sha>.json   cached registry indexes
cache/repos/       cloned git-backed registries
installed.json     install records
execution.log      NDJSON execution history
```

## Development

```sh
make build     # go build -o clawx .
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt -s -w .
make smoke     # serve ./testdata/packages on :8080
```
