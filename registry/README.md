# clawx package registry

This directory is a self-contained clawx registry served straight from GitHub —
no server process required. Packages live in [packages/](packages/) and
[index.yaml](index.yaml) is the pre-built registry index with pinned SHA256s.

**This is the built-in default registry**: every clawx install merges
`https://raw.githubusercontent.com/debarshibasak/clawx/master/registry` into
its config automatically, so `clawx list` and `clawx run <name>` work out
of the box with no `clawx add`. Set `CLAWX_NO_DEFAULT_REGISTRY=1` to opt out.

## Using GitHub as the registry

**Git mode (default, no index needed).** Clones the repo into
`~/.clawx/cache/repos/` and indexes every package in the tree:

```
clawx add github.com/debarshibasak/clawx
```

**Server mode over raw.githubusercontent.com.** Uses the checked-in
`index.yaml`; packages are fetched over HTTPS and verified against the pinned
SHA256s:

```
clawx add https://raw.githubusercontent.com/debarshibasak/clawx/master/registry --server
```

Then:

```
clawx list
clawx run dockerize
```

## Packages

The catalog currently holds **351** packages. Browse it with `clawx list`, or
search it with `clawx search <term>`; [index.yaml](index.yaml) is the
authoritative listing. Broadly:

| Category | Count | Examples |
|---|---|---|
| `install-*` — install a tool on this machine | 187 | `install-docker`, `install-ripgrep`, `install-terraform`, `install-dbeaver` |
| `setup-*` — run a service locally in Docker | 50 | `setup-postgres`, `setup-kafka`, `setup-keycloak`, `setup-qdrant` |
| Project scaffolding & generators | ~40 | `dockerize`, `k8s-manifests`, `helm-chart-gen`, `gha-go-ci`, `openapi-gen` |
| Code, test & security audits | ~35 | `code-review-local`, `dead-code-finder`, `secret-scanner`, `threat-model` |
| Docs & release | ~15 | `readme-writer`, `adr-writer`, `runbook-gen`, `semver-advisor` |
| Endpoint / MDM management | ~25 | `mdm-enrollment-report`, `device-compliance-report`, `filevault-status-report`, `osquery-inventory-query` |

The endpoint management packages audit the machine they run on — enrollment
state, disk encryption, firewall, patch level, startup items, trusted
certificate roots — and are read-only by construction: they report and draft
plans, they never enroll, wipe, or change a setting.

## Adding or editing a package

1. Add or edit a `*.md` file in `packages/` (YAML front matter + markdown body;
   see [internal/pkg/types.go](../internal/pkg/types.go) for the schema —
   `name` is required, everything else optional).
2. Regenerate the index from the repo root:

   ```
   go run ./registry/genindex
   ```

3. Commit both the package file and `index.yaml`. The index must be
   regenerated on every content change — `clawx run` hard-fails on a
   SHA256 mismatch.

Note the `package_url` entries in `index.yaml` point at the `master` branch of
`github.com/debarshibasak/clawx`; pass `-base-url` to `genindex` if the
registry moves to another repo or branch.
