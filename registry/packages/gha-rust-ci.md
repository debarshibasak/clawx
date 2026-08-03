---
name: gha-rust-ci
version: 1.0.0
description: Add a GitHub Actions CI workflow for a Rust project (fmt, clippy, test)
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a GitHub Actions CI workflow to the Rust project at the current working directory. Use the bash tool.

1. Confirm `Cargo.toml` exists; if not, stop and report. If `.github/workflows/` already contains a workflow that builds or tests the project, report it and stop.
2. Read the edition and any `rust-version` from `Cargo.toml`, and note whether this is a workspace.
3. Write `.github/workflows/ci.yml` triggered on `push` to the default branch and on `pull_request`, with a job that checks out the code, installs the stable toolchain with the `rustfmt` and `clippy` components, caches `~/.cargo` and `target/`, then runs `cargo fmt --all -- --check`, `cargo clippy --all-targets -- -D warnings`, and `cargo test --all`.
4. Run those three commands locally now and report their results.

Do not commit the workflow and do not apply formatting fixes — report them instead.
