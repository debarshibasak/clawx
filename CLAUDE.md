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
./clawx run hello-world
```

Note: `run` shells out to the agent CLI selected by `CLAWX_PROVIDER` (default: `claude`; also `codex`, `opencode`, `gemini`, `agy`). The binary is looked up via `PATH` plus a few common install locations; `CLAWX_PROVIDER_BIN` overrides the lookup entirely. See [internal/agent/agent.go](internal/agent/agent.go).

## Architecture

Clawx is an **agent-driven** "package manager." A package is a markdown file with YAML front matter; installing it means fetching the file from a registry, verifying its SHA256, showing an approval prompt, and then executing it by invoking an agent CLI with the markdown body as its system prompt. There is no code generation or compilation step — the "install" is a governed agent invocation.

### Two binaries, one module

Both the CLI and registry server live in the same Go module and are built from [main.go](main.go) → [cmd/root.go](cmd/root.go). Subcommands: `add`, `list`, `search`, `run`, `info`, `uninstall`, `update`, `history`, `pipeline`, `rolladice`, `server`. `run` is the package-execution path (defined in [cmd/install.go](cmd/install.go), aliased `install` for backward compatibility); when its argument is an existing `.yaml`/`.yml` file it delegates to `runPipelineFile` in [cmd/run.go](cmd/run.go), which also backs the `pipeline` subcommand. `clawx help` prints a full user guide from `rootCmd.Long`. The `server` subcommand starts the registry HTTP server from [server/server.go](server/server.go), which auto-builds `index.yaml` by scanning `*.md` files in its `--dir` at request time (no on-disk index file is written).

### Provider abstraction ([internal/agent/](internal/agent/))

The agent CLI is abstracted behind a `Provider` interface (`Name`, `Run`, `Summarize`, `Recommend`) selected at runtime by the `CLAWX_PROVIDER` env var via `agent.Get()` in [internal/agent/agent.go](internal/agent/agent.go). `Run` executes a package; `Summarize` (used by `info`) and `Recommend` (used by `rolladice`) are read-only invocations with **no tools granted**. Built-in providers:

- **claude** ([internal/agent/claude.go](internal/agent/claude.go)) — writes the markdown body to a temp file and passes it via `--system-prompt-file`; `allowed_tools` is forwarded as `--allowedTools`. This is the only provider where `allowed_tools` is enforced at the subprocess boundary. `Run` is always headless (`--print`, plus a fallback user prompt when none is given) — without that the CLI opens its interactive REPL and the recorded exit code is meaningless. The prompt argument must precede `--allowedTools`, which is variadic and would otherwise swallow it. Output is requested as `--output-format stream-json` and rendered by [internal/agent/progress.go](internal/agent/progress.go).
- **codex** ([internal/agent/codex.go](internal/agent/codex.go)) — invokes `codex exec -` and pipes the prompt via stdin. `allowed_tools` is **not** forwarded; Codex governs tool access through its own approval/sandbox modes.
- **opencode** ([internal/agent/opencode.go](internal/agent/opencode.go)) — invokes `opencode run` with the prompt via stdin. `allowed_tools` is **not** forwarded; OpenCode governs tool access via its own config.
- **gemini** ([internal/agent/gemini.go](internal/agent/gemini.go)) — delivers the markdown body as the system prompt via a temp file pointed to by the `GEMINI_SYSTEM_MD` env var (a full replacement of gemini's built-in prompt); the user prompt goes via `-p`. `allowed_tools` is **not** forwarded; Gemini CLI governs tool access via its own approval modes. Never pass `--yolo`.
- **agy** ([internal/agent/agy.go](internal/agent/agy.go), alias `antigravity`) — invokes Google's Antigravity CLI with the whole prompt as the `-p` argument (agy documents no system-prompt-file or stdin mode). `allowed_tools` is **not** forwarded; agy governs tool access via its own permission prompts. Never pass `--dangerously-skip-permissions`.

### Progress rendering ([internal/agent/progress.go](internal/agent/progress.go))

`claudeProvider.Run` parses the CLI's `stream-json` event stream instead of forwarding stdout verbatim. `consumeClaudeStream` decodes one JSON event per line and feeds `claudeRenderer`, which has two modes:

- **default** — a single live spinner line on **stderr** (`⠹ claude · 12s · todos 1/4 · 3 tool calls · Bash: brew install htop`), rewritten in place and cleared on exit. The agent's narrative and final summary are *not* printed; clawx's own footer reports the outcome. When stderr is not a TTY the spinner is suppressed and only todo transitions are logged, so piped output and CI logs stay clean.
- **verbose** (`clawx run --verbose` → `agent.SetVerbose`, or `CLAWX_VERBOSE=1`) — streams assistant text, `→ Tool: detail` lines, and a rendered checkbox todo list on stdout as they arrive.

`TodoWrite` tool calls are intercepted and turned into the todo display rather than shown as a tool call. Keep the parsing tolerant: unknown event types and unparsable lines are skipped, never fatal. The renderer is covered by table-free unit tests in `progress_test.go` that feed a fixture stream — extend those when adding event types.

Shared helpers (`writeTempPrompt`, `exitCodeFrom`, the summarization system prompt) live in [internal/agent/common.go](internal/agent/common.go). When adding a new provider, implement the `Provider` interface, register it in `agent.Get()`, and document how (or whether) it honors the declared `allowed_tools`.

### Run pipeline (the critical path)

[cmd/install.go](cmd/install.go) defines `runCmd` and orchestrates the full flow — the best single file to read to understand the system:

1. Load `~/.clawx/config.json` ([internal/config](internal/config/config.go)).
2. Concurrently fetch each registry's `index.yaml` with TTL-based on-disk caching under `~/.clawx/cache/` ([internal/registry/registry.go](internal/registry/registry.go), [internal/registry/cache.go](internal/registry/cache.go)). GitHub URLs like `github.com/owner/repo` are normalized to `raw.githubusercontent.com/owner/repo/main` by [internal/registry/github.go](internal/registry/github.go).
3. Resolve missing `depends_on` packages via [internal/deps](internal/deps/). A dependency counts as **satisfied** if it is in `installed.json` *or* every executable it declares under `provides` resolves on `PATH` (`deps.Resolver.Satisfied`) — a satisfied dep is pruned along with its whole subtree. Whatever is left is printed as a tree and installed only after an explicit `[y/N]`; declining aborts the run. The dependency installs themselves are non-interactive (`AutoApprove=true`).
4. Download the package markdown, normalize `\r\n` → `\n` (so SHAs match across platforms), and **hard-fail** on SHA256 mismatch vs. the registry entry ([internal/pkg/parser.go](internal/pkg/parser.go), [internal/pkg/sha.go](internal/pkg/sha.go)).
5. Parse YAML front matter into `FrontMatter` ([internal/pkg/types.go](internal/pkg/types.go)) and split off the markdown body. Resolve typed `params` (defaults, required-prompting) via [internal/pkg/params.go](internal/pkg/params.go).
6. Show an approval prompt ([internal/prompt/approval.go](internal/prompt/approval.go)) listing required env vars, declared `allowed_tools`, `depends_on` status, resolved params, and the selected provider name (so the user knows which agent they're authorizing).
7. Call `prov.Run(p, params, userPrompt)`. Each provider prepends `pkg.FormatParamsSection(...)` to the body so the agent sees resolved parameter values.
8. Record the installation in `~/.clawx/installed.json` ([internal/db/installed.go](internal/db/installed.go)) and append an NDJSON line to `~/.clawx/execution.log` ([internal/log/execution.go](internal/log/execution.go)).

The CLI exits with the child agent process's exit code.

### `info` and `rolladice` are separate, tool-less invocations

`Provider.Summarize` is called from [cmd/info.go](cmd/info.go), and `Provider.Recommend` from [cmd/rolladice.go](cmd/rolladice.go), each with a system prompt that explicitly forbids tool use. For the `claude` provider this means **no** `--allowedTools` flag — the zero-tool posture is enforced at the subprocess boundary and is the security contract of both commands. Other providers rely on prompt-level instructions plus their native sandboxing; do not add `--allowedTools` (or the equivalent) to any `Summarize` or `Recommend` implementation.

### `rolladice` (workspace-aware recommendations)

[cmd/rolladice.go](cmd/rolladice.go) answers "what should I install next?" by combining a local workspace scan with the catalogs served by the configured registries:

1. Fetch every registry index (same cached path as `list`) and load `installed.json`.
2. Unless `--fast`, walk `--dir` (default `.`) via [internal/scan](internal/scan/scan.go), classifying **projects** (ecosystem manifests), **libraries** (parsed from those manifests), **containers** (Dockerfile, compose, Kubernetes, Helm, devcontainer), and **notable files** (CI, IaC, build, test, lint, data, docs). The walk is bounded (depth, file count, per-kind caps) and skips vendored directories. Only manifests are read — `.env` files and source files are recorded by path and never opened.
3. Turn the report into a signal vocabulary (`scan.Signals`) and rank uninstalled catalog packages with [internal/recommend](internal/recommend/recommend.go). `Input.Present` carries the packages the machine already satisfies via `PATH` (`deps.PresentOnSystem`); they are folded in with `installed.json` so a tool you already have is never recommended and never counts as an unmet dependency. The PATH probe happens in `cmd/rolladice.go`, not in `recommend`, which stays pure. Scoring is deterministic and offline: unmet dependencies of installed packages outrank packages that build on installed ones, which outrank workspace-signal and vocabulary matches. If fewer than `--limit` packages score, the list is topped up alphabetically.
4. Print the shortlist, then hand a briefing (workspace + installed + catalog + shortlist, built by `recommend.Briefing`) to `Provider.Recommend` for a narrative recommendation.

Flags: `--fast` (skip the scan and the agent — rank from `installed.json` alone, returns in milliseconds), `--no-agent` (print the offline shortlist only), `--dir`, `--refresh`, `--limit`. `internal/scan` and `internal/recommend` are pure functions over their inputs and are covered by unit tests — keep them deterministic so the shortlist never reorders between runs.

### User state lives in `~/.clawx/`

Everything persisted by the CLI lives under `~/.clawx/`: `config.json` (registries + TTL), `cache/<url-sha>.json` (cached registry indexes with `FetchedAt` + `TTLSeconds`), `cache/repos/` (cloned git-backed registries), `installed.json` (installed records), and `execution.log` (NDJSON execution history). `config.EnsureDirs()` runs as a `PersistentPreRunE` on root so every subcommand sees the dirs.

### Default registry

The CLI ships with a built-in default registry — `https://raw.githubusercontent.com/debarshibasak/clawx/master/registry`, i.e. the [registry/](registry/) directory of this repo served over GitHub raw. `config.Load()` merges it into every loaded config (deduped by URL) so `list`/`install` work with no prior `clawx add`; it is never persisted to `config.json` unless the user adds it explicitly. Opt out with `CLAWX_NO_DEFAULT_REGISTRY=1`. Packages live in `registry/packages/`; after editing one, regenerate `registry/index.yaml` with `go run ./registry/genindex` or installs will fail SHA verification (see [registry/README.md](registry/README.md)).

### Environment flags

- `CLAWX_PROVIDER` — selects the agent CLI: `claude` (default), `codex`, `opencode`, `gemini`, `agy` (alias `antigravity`). Unknown values error out at `agent.Get()`.
- `CLAWX_NO_DEFAULT_REGISTRY=1` — don't inject the built-in default registry into the loaded config.
- `CLAWX_PROVIDER_BIN` — absolute path override for the agent binary, bypassing `PATH` and fallback-location lookup.
- `CLAWX_INSTALL_IDS=1` — generate and persist a UUID per install, surfaced in `InstalledRecord.InstallID` and each execution log entry ([internal/pkg/installid.go](internal/pkg/installid.go)).
- `CLAWX_VERBOSE=1` — stream the agent's output as if `clawx run --verbose` had been passed ([internal/agent/progress.go](internal/agent/progress.go)).

### Releases

Releases are cut manually. `make release VERSION=<tag>` cross-compiles the `PLATFORMS` matrix into `dist/` with a `checksums.txt`, then publishes via `gh`: it creates the GitHub release with generated notes, or — if a release for the tag already exists — uploads the assets to it with `--clobber`. The tag must already exist locally (the target fails fast otherwise):

```
git tag -m "clawx <tag>" <tag> && git push origin <tag>
make release VERSION=<tag>
```

The `install-clawx` package in `registry/packages/` resolves the latest release through the GitHub API and downloads by asset name, so keep the naming `clawx_<tag>_<os>_<arch>.tar.gz` stable.

`make build`, `make install`, and `make release` link build stamps into `cmd` via `-ldflags -X` (`cmd.version`, `cmd.commit`, `cmd.date`) and `clawx version` reports them ([cmd/version.go](cmd/version.go)). A plain `go build .` leaves them unset; `versionString`/`commitString`/`buildDate` then fall back to `debug.ReadBuildInfo` (the module version for `go install`, the `vcs.revision`/`vcs.time` stamps otherwise), so the command never reports an empty version. Setting `rootCmd.Version` is what gives cobra the `--version` flag.

### Package file format

YAML front matter delimited by `---` on its own line, followed by the markdown body that becomes the agent's system prompt. See the authoritative struct in [internal/pkg/types.go](internal/pkg/types.go) (`FrontMatter`) and fixtures in [testdata/packages/](testdata/packages/). `name` is required; everything else is optional.

`provides` lists the executables a package puts on `PATH` and is what makes "already on this machine" detectable — every `install-*` package should declare it (`install-gh-cli` → `gh`, `install-golang` → `go`). Omit it when there is no PATH binary to look for (GUI apps like `install-lens`, shell functions like `install-nvm`); those fall back to `installed.json` alone. `provides` is mirrored into `RegistryEntry` so the resolver can read it straight from `index.yaml` without fetching the package.

Only declare a `depends_on` for a tool the package genuinely cannot run without. Many packages use a tool *if available* and degrade gracefully ("run `hadolint` if installed — do not install it", "validate with `kubectl --dry-run` if kubectl is available"); those must not declare it, or clawx would install tools the package explicitly promises not to. Multi-ecosystem packages that branch on the detected project type (`outdated-deps-report`, `test-coverage-report`) likewise declare nothing — a Go repo should not be made to install Rust and Node. `allowed_tools` is a **security boundary only for the `claude` provider** — other providers surface it to the user in the approval prompt but enforce tool access through their own mechanisms. Keep this asymmetry in mind when reviewing packages or adding providers.
