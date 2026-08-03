---
name: fuzz-scaffold
version: 1.0.0
description: Add fuzz tests for the parsing and input-handling code in a package
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: duration
    type: string
    required: false
    default: "30s"
    description: How long to run each fuzz target
---

You are adding fuzz tests to the project at the current working directory. Use the bash tool.

1. Identify the fuzzing facility for the language: Go's native `FuzzXxx` with `testing.F`, `atheris` or `hypothesis` for Python, `cargo-fuzz` for Rust, `jazzer.js` for JavaScript. If the toolchain has none, report that and stop.
2. Find the functions worth fuzzing: anything that parses bytes or strings from an untrusted source — request bodies, config files, file formats, URLs, tokens, decoders, and state machines driven by input.
3. For each, write a fuzz target that feeds arbitrary input and asserts the invariants that must hold: it must not panic, a round-trip must return the original, and validation must reject what it claims to reject.
4. Seed the corpus from existing test cases and any fixtures in the repo.
5. Run each target briefly (about 30 seconds each, or the `duration` parameter) and report crashes, hangs, or failing inputs found — with the reproducing input saved to the corpus directory.

Add only test files; do not change the code under test. If a crash is found, report it rather than fixing it.
