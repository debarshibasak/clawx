# clawx package registry

This directory is a self-contained clawx registry served straight from GitHub —
no server process required. Packages live in [packages/](packages/) and
[index.yaml](index.yaml) is the pre-built registry index with pinned SHA256s.

**This is the built-in default registry**: every clawx install merges
`https://raw.githubusercontent.com/debarshibasak/clawx/master/registry` into
its config automatically, so `clawx list` and `clawx install <name>` work out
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
clawx install dockerize
```

## Packages

| Package | Description | Depends on |
|---|---|---|
| `git-commit-pro` | Commit message for staged changes | — |
| `readme-writer` | Generate README.md from the codebase | — |
| `dockerize` | Dockerfile + .dockerignore | — |
| `k8s-manifests` | Kubernetes Deployment/Service manifests | `dockerize` |
| `gitignore-gen` | Create or extend .gitignore | — |
| `license-adder` | Add a LICENSE file | — |
| `changelog-gen` | CHANGELOG.md from git history | — |
| `release-checklist` | Pre-release checklist + version bump | `changelog-gen` |
| `test-scaffold` | Scaffold missing unit tests | — |
| `gh-release-notes` | Draft GitHub release notes (needs `GITHUB_TOKEN`) | — |
| `makefile-gen` | Makefile with standard targets | — |

## Adding or editing a package

1. Add or edit a `*.md` file in `packages/` (YAML front matter + markdown body;
   see [internal/pkg/types.go](../internal/pkg/types.go) for the schema —
   `name` is required, everything else optional).
2. Regenerate the index from the repo root:

   ```
   go run ./registry/genindex
   ```

3. Commit both the package file and `index.yaml`. The index must be
   regenerated on every content change — `clawx install` hard-fails on a
   SHA256 mismatch.

Note the `package_url` entries in `index.yaml` point at the `master` branch of
`github.com/debarshibasak/clawx`; pass `-base-url` to `genindex` if the
registry moves to another repo or branch.
