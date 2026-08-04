# Contributing to Clawx

Thanks for considering it. There are two very different ways to contribute, and
the easier one requires no Go at all.

## Track 1: contribute a package (no Go required)

A package is one markdown file. The complete walkthrough — template, local
testing, pull request — is
**[Create your first Clawx package in five minutes](docs/first-package.md)**.

The short version:

1. Add `registry/packages/<your-package>.md` (YAML front matter + markdown
   body; only `name` is required).
2. Regenerate the index — installs fail SHA verification without this:

   ```sh
   go run ./registry/genindex
   ```

3. Test it locally against a local registry server (see the walkthrough), then
   open a PR with both the package file and the regenerated `index.yaml`.

Package review criteria (what maintainers look for):

- **Bounded**: numbered steps, explicit stop conditions, and a final paragraph
  of things the package must never do (commit, push, delete, install tools,
  print secrets — whatever applies).
- **Safe by default**: report-only unless the user opts into changes via a
  parameter; refuses to run on a dirty git tree if it edits files.
- **Verifiable**: the package proves its work (re-runs tests, re-builds,
  compares before/after) instead of asserting success.
- **Minimal tool grants**: request only the tools the steps need.

## Track 2: contribute to the CLI/server (Go)

Read [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) first — it is short and
explains where everything lives. [ROADMAP.md](ROADMAP.md) lists directions that
are already agreed; issues labeled
[`good first issue`](https://github.com/debarshibasak/clawx/labels/good%20first%20issue)
are scoped for a first PR.

### Setup

```sh
git clone https://github.com/debarshibasak/clawx
cd clawx
go build -o clawx .        # or: make build
```

### Before you push

```sh
make test      # go test ./...
make vet       # go vet ./...
make fmt       # gofmt -s -w .
```

CI runs build, vet, test, a gofmt check, and verifies `registry/index.yaml` is
in sync with `registry/packages/` — the same commands, so a green local run
means a green PR.

For an end-to-end smoke test against the bundled fixtures:

```sh
./clawx server --dir ./testdata/packages --port 8080   # terminal 1
./clawx add http://localhost:8080 --server             # terminal 2
./clawx run hello-world
```

`clawx run` shells out to a real agent CLI (`claude` by default, see
`CLAWX_PROVIDER`), so end-to-end runs need one installed and authenticated.
Unit tests do not.

### Guidelines

- Keep `internal/scan` and `internal/recommend` deterministic — they are pure
  functions over their inputs and their tests depend on stable ordering.
- New providers implement the `Provider` interface
  ([internal/agent/agent.go](internal/agent/agent.go)), get registered in
  `agent.Get()`, and must document how (or whether) they enforce
  `allowed_tools`. Never grant tools in `Summarize` or `Recommend` — the
  zero-tool posture of `info` and `rolladice` is a security contract.
- Anything security-relevant (SHA verification, approval prompt, tool
  forwarding) gets extra scrutiny; explain the reasoning in the PR description.
- Write commit messages in the imperative ("add X", "fix Y") — one logical
  change per commit where practical.

## Questions

Open an issue. Security problems go through [SECURITY.md](SECURITY.md), not
the public tracker.
