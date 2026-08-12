# Architecture

Clawx is small on purpose: one Go module, two roles (CLI and registry server),
no daemon, no database. This document is the map a contributor needs before
their first PR.

## The one-paragraph version

A **package** is a markdown file: YAML front matter (metadata) + body (an agent
system prompt). A **registry** is anything that serves an `index.yaml` naming
packages, their URLs, and their SHA256 hashes. The CLI fetches a package,
verifies its hash against the index, shows an approval prompt, and executes the
body under an agent CLI (`claude` by default) selected by `CLAWX_PROVIDER`.
The result is recorded locally. That's the whole system.

## Repository layout

```
main.go, cmd/           cobra commands; cmd/install.go is the critical path
server/                 registry HTTP server (`clawx server`)
internal/agent/         Provider interface + claude/codex/opencode/gemini/agy
internal/pkg/           package parsing, SHA256, params, types
internal/registry/      index fetching, TTL cache, github URL normalization
internal/deps/          transitive depends_on resolution (installed.json + PATH)
internal/prompt/        the approval prompt
internal/config/        ~/.clawx/config.json
internal/db/            ~/.clawx/installed.json
internal/log/           ~/.clawx/execution.log (NDJSON)
internal/scan/          workspace scanning for rolladice
internal/recommend/     deterministic ranking for rolladice
registry/               the built-in default registry (packages/ + index.yaml)
registry/genindex/      regenerates registry/index.yaml
testdata/packages/      fixtures for the e2e smoke flow
```

## The run pipeline (cmd/install.go)

`clawx run <name>` is the system's critical path; everything else supports it:

```
config.Load ──► registry.FetchAll (concurrent, TTL cache)
      │
      ▼
deps.Resolve ──► install missing depends_on (prompted; PATH-satisfied deps pruned)
      │
      ▼
pkg.FetchRaw ──► CRLF→LF normalize ──► pkg.Verify (SHA256, hard fail)
      │
      ▼
pkg.Parse ──► pkg.ResolveParams (defaults, prompt for required)
      │
      ▼
prompt.Show ──► approval: tools, env, params, deps, SHA, provider name
      │
      ▼
provider.Run ──► agent CLI subprocess; body = system prompt
      │
      ▼
db.Put (installed.json) + execlog.Append (execution.log)
      │
      ▼
exit with the agent's exit code
```

Two invariants worth internalizing:

- **CRLF normalization happens before hashing** on every path (HTTP fetch,
  file read, genindex), so a SHA computed on Windows matches one computed on
  Linux.
- The CLI **exits with the child agent's exit code** — clawx never reinterprets
  success or failure.

## The provider abstraction (internal/agent/)

```go
type Provider interface {
    Name() string
    Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error)
    Summarize(p *pkg.Package) error   // used by `clawx info`  — zero tools
    Recommend(briefing string) error  // used by `rolladice`   — zero tools
}
```

`Run` executes a package. `Summarize` and `Recommend` are read-only calls whose
system prompts forbid tool use — and under the claude provider no
`--allowedTools` flag is passed at all, making the zero-tool posture a
subprocess-boundary guarantee. **Never add tool grants to those two methods.**

The provider asymmetry that shapes the security model: only the claude CLI has
a flag to scope tools per invocation, so only the `claude` provider enforces
`allowed_tools`. The other providers surface it in the approval prompt and rely
on their own sandboxing. When adding a provider, document which side of this
line it falls on.

Progress rendering (internal/agent/progress.go) parses claude's `stream-json`
events into either a single live spinner line (default, stderr) or a full
streamed narrative (`--verbose`). Parsing is deliberately tolerant: unknown
event types are skipped, never fatal.

## Registries

Three flavors, one contract (an `index.yaml` + fetchable package files):

- **git** (default for `clawx add`): repo cloned under `~/.clawx/cache/repos/`,
  index built from its `*.md` files.
- **server**: the `clawx server` binary, which scans `--dir` and builds
  `index.yaml` per request — no on-disk index.
- **built-in default**: `registry/` of this repo served over GitHub raw,
  merged into every config unless `CLAWX_NO_DEFAULT_REGISTRY=1`.

Indexes are cached on disk with a TTL (`~/.clawx/cache/<url-sha>.json`).
After editing anything in `registry/packages/`, run `go run ./registry/genindex`
— CI fails otherwise, because a stale index means SHA mismatches for everyone.

## Local state

Everything lives under `~/.clawx/`: `config.json`, `cache/`, `installed.json`,
`execution.log`. `config.EnsureDirs()` runs before every subcommand. There is
no global state anywhere else.

## Testing

- Unit tests: `internal/agent` (stream renderer), `internal/pkg` (parser/SHA),
  `internal/scan` + `internal/recommend` (must stay deterministic — ranking
  order is asserted).
- End-to-end: serve `testdata/packages/` and run `hello-world` (see
  CONTRIBUTING.md). This needs a real agent CLI installed.
