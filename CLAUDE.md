# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

Build the CLI binary (produces `./clawx` at the repo root):

```
go build -o clawx .
```

Run tests / vet / tidy:

```
go test ./...
go test ./internal/pkg -run TestParse   # single package / single test
go vet ./...
go mod tidy
```

End-to-end smoke test against the bundled fixtures in `testdata/`:

```
./clawx server --dir ./testdata/packages --port 8080   # terminal 1
./clawx add http://localhost:8080 --server             # terminal 2
./clawx list
./clawx install hello-world
```

Note: `install` shells out to the agent CLI selected by `CLAWX_PROVIDER` (default: `claude`; also `codex`, `opencode`). The binary is looked up via `PATH` plus a few common install locations; `CLAWX_PROVIDER_BIN` overrides the lookup entirely. See [internal/agent/agent.go](internal/agent/agent.go).

## Architecture

Clawx is an **agent-driven** "package manager." A package is a markdown file with YAML front matter; installing it means fetching the file from a registry, verifying its SHA256, showing an approval prompt, and then executing it by invoking an agent CLI with the markdown body as its system prompt. There is no code generation or compilation step — the "install" is a governed agent invocation.

### Two binaries, one module

Both the CLI and registry server live in the same Go module and are built from [main.go](main.go) → [cmd/root.go](cmd/root.go). Subcommands: `add`, `list`, `install`, `info`, `uninstall`, `update`, `history`, `server`. The `server` subcommand starts the registry HTTP server from [server/server.go](server/server.go), which auto-builds `index.yaml` by scanning `*.md` files in its `--dir` at request time (no on-disk index file is written).

### Provider abstraction ([internal/agent/](internal/agent/))

The agent CLI is abstracted behind a `Provider` interface (`Name`, `Run`, `Summarize`) selected at runtime by the `CLAWX_PROVIDER` env var via `agent.Get()` in [internal/agent/agent.go](internal/agent/agent.go). Built-in providers:

- **claude** ([internal/agent/claude.go](internal/agent/claude.go)) — writes the markdown body to a temp file and passes it via `--system-prompt-file`; `allowed_tools` is forwarded as `--allowedTools`. This is the only provider where `allowed_tools` is enforced at the subprocess boundary.
- **codex** ([internal/agent/codex.go](internal/agent/codex.go)) — invokes `codex exec -` and pipes the prompt via stdin. `allowed_tools` is **not** forwarded; Codex governs tool access through its own approval/sandbox modes.
- **opencode** ([internal/agent/opencode.go](internal/agent/opencode.go)) — invokes `opencode run` with the prompt via stdin. `allowed_tools` is **not** forwarded; OpenCode governs tool access via its own config.

Shared helpers (`writeTempPrompt`, `exitCodeFrom`, the summarization system prompt) live in [internal/agent/common.go](internal/agent/common.go). When adding a new provider, implement the `Provider` interface, register it in `agent.Get()`, and document how (or whether) it honors the declared `allowed_tools`.

### Install pipeline (the critical path)

[cmd/install.go](cmd/install.go) orchestrates the full flow and is the best single file to read to understand the system:

1. Load `~/.clawx/config.json` ([internal/config](internal/config/config.go)).
2. Concurrently fetch each registry's `index.yaml` with TTL-based on-disk caching under `~/.clawx/cache/` ([internal/registry/registry.go](internal/registry/registry.go), [internal/registry/cache.go](internal/registry/cache.go)). GitHub URLs like `github.com/owner/repo` are normalized to `raw.githubusercontent.com/owner/repo/main` by [internal/registry/github.go](internal/registry/github.go).
3. Auto-resolve missing `depends_on` packages via [internal/deps](internal/deps/) and install them non-interactively first (same pipeline, `AutoApprove=true`).
4. Download the package markdown, normalize `\r\n` → `\n` (so SHAs match across platforms), and **hard-fail** on SHA256 mismatch vs. the registry entry ([internal/pkg/parser.go](internal/pkg/parser.go), [internal/pkg/sha.go](internal/pkg/sha.go)).
5. Parse YAML front matter into `FrontMatter` ([internal/pkg/types.go](internal/pkg/types.go)) and split off the markdown body. Resolve typed `params` (defaults, required-prompting) via [internal/pkg/params.go](internal/pkg/params.go).
6. Show an approval prompt ([internal/prompt/approval.go](internal/prompt/approval.go)) listing required env vars, declared `allowed_tools`, `depends_on` status, resolved params, and the selected provider name (so the user knows which agent they're authorizing).
7. Call `prov.Run(p, params, userPrompt)`. Each provider prepends `pkg.FormatParamsSection(...)` to the body so the agent sees resolved parameter values.
8. Record the installation in `~/.clawx/installed.json` ([internal/db/installed.go](internal/db/installed.go)) and append an NDJSON line to `~/.clawx/execution.log` ([internal/log/execution.go](internal/log/execution.go)).

The CLI exits with the child agent process's exit code.

### `info` is a separate, tool-less invocation

`Provider.Summarize` is called from [cmd/info.go](cmd/info.go) with a system prompt that explicitly forbids tool use. For the `claude` provider this means **no** `--allowedTools` flag — the zero-tool posture is enforced at the subprocess boundary and is the security contract of `clawx info`. Other providers rely on prompt-level instructions plus their native sandboxing; do not add `--allowedTools` (or the equivalent) to any `Summarize` implementation.

### User state lives in `~/.clawx/`

Everything persisted by the CLI lives under `~/.clawx/`: `config.json` (registries + TTL), `cache/<url-sha>.json` (cached registry indexes with `FetchedAt` + `TTLSeconds`), `cache/repos/` (cloned git-backed registries), `installed.json` (installed records), and `execution.log` (NDJSON execution history). `config.EnsureDirs()` runs as a `PersistentPreRunE` on root so every subcommand sees the dirs.

### Environment flags

- `CLAWX_PROVIDER` — selects the agent CLI: `claude` (default), `codex`, `opencode`. Unknown values error out at `agent.Get()`.
- `CLAWX_PROVIDER_BIN` — absolute path override for the agent binary, bypassing `PATH` and fallback-location lookup.
- `CLAWX_INSTALL_IDS=1` — generate and persist a UUID per install, surfaced in `InstalledRecord.InstallID` and each execution log entry ([internal/pkg/installid.go](internal/pkg/installid.go)).

### Package file format

YAML front matter delimited by `---` on its own line, followed by the markdown body that becomes the agent's system prompt. See the authoritative struct in [internal/pkg/types.go](internal/pkg/types.go) (`FrontMatter`) and fixtures in [testdata/packages/](testdata/packages/). `name` is required; everything else is optional. `allowed_tools` is a **security boundary only for the `claude` provider** — other providers surface it to the user in the approval prompt but enforce tool access through their own mechanisms. Keep this asymmetry in mind when reviewing packages or adding providers.
