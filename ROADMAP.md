# Roadmap

A living document — items move as reality intervenes. Opened as issues when
they become concrete; PRs against any of these are welcome (comment on or open
the issue first for the bigger ones).

## Near term

- **`clawx validate <file.md>`** — lint a package before submitting it:
  front-matter schema, param types, undeclared params referenced in the body,
  missing guardrails section. Today validation happens implicitly at parse
  time; authors deserve a first-class command.
- **Package testing harness** — run a package against a fixture directory and
  assert on the outcome (files created, exit code), so registry PRs can be
  smoke-tested in CI.
- **Windows story** — a PowerShell install script and documentation parity
  (`install.sh` is macOS/Linux only today).
- **Shell completion docs** — cobra already generates bash/zsh/fish
  completions (`clawx completion`); document and package them.
- **Signed releases** — keyless cosign signatures on `checksums.txt` via the
  release workflow (landed; first signed tag pending).

## Medium term

- **Author signatures on packages** — SHA256 pins content to the index; a
  signature layer would pin it to an author, making registry compromise
  detectable. Likely sigstore-based.
- **Lockfile for pipelines** — pin exact package SHAs for a pipeline so a
  re-run months later executes byte-identical instructions.
- **Registry namespacing** — `owner/package` naming to disambiguate across
  registries and prepare for a community registry.
- **Provider parity for tool scoping** — track upstream flags in codex,
  gemini, opencode, and agy that would let clawx enforce `allowed_tools` at
  the subprocess boundary beyond the claude provider, and adopt them as they
  appear.
- **Structured run artifacts** — packages that produce reports
  (`MODERNIZE.md`, `SECURITY_REVIEW.md`, ...) could register them in the
  execution log for `clawx history` to surface.

## Explicit non-goals

- **Clawx is not an agent.** It orchestrates existing agent CLIs; it will not
  grow its own model integration.
- **Not a general workflow engine.** Pipelines stay linear and simple;
  anything needing DAGs, retries, and schedulers belongs elsewhere.
- **No telemetry.** The execution log is local and stays local.
