## What

<!-- One or two sentences: what does this PR do, and why? -->

## Type

- [ ] New package / package change (`registry/packages/`)
- [ ] CLI / server code
- [ ] Docs

## Checklist

- [ ] `make test` and `make vet` pass locally
- [ ] `gofmt -s -w .` produces no diff (code changes)

**For package changes:**

- [ ] `go run ./registry/genindex` was run and the regenerated `registry/index.yaml` is included
- [ ] The package is report-only by default; changes are gated behind a parameter
- [ ] It has explicit stop conditions and a closing list of things it must never do
- [ ] `allowed_tools` requests only what the steps need
- [ ] Tested locally via `clawx server --dir ... --port 8080` + `clawx run <name>` (see [docs/first-package.md](../docs/first-package.md))
