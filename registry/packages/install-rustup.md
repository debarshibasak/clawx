---
name: install-rustup
version: 1.0.0
description: Install the Rust toolchain using rustup
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - cargo
  - rustc
params: []
---

You are installing Rust (via rustup) on the user's machine. Use the bash tool.

1. Check whether Rust (via rustup) is already installed by running `rustc --version && cargo --version`. If that succeeds, report the installed version and stop.
2. On macOS with Homebrew available, prefer `brew install rustup`.
3. Otherwise use the official installer: `curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh -s -- -y`. Download the script to a temporary file first, tell the user in one line what it is about to do, then execute it.
4. The installer may print PATH or shell-setup instructions — relay them to the user verbatim, but do not edit shell profiles or dotfiles yourself.
   For this session, source `$HOME/.cargo/env` before verifying.
5. Verify with `rustc --version && cargo --version` and report the installed version. If the new binary is not on PATH in this session, use its full install path for the check and say so.

If any step fails, report the error output and stop.
