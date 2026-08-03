---
name: benchmark-scaffold
version: 1.0.0
description: Scaffold benchmarks for the hot paths of a package
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: target
    type: string
    required: false
    default: "."
    description: Package or directory to benchmark
---

You are adding benchmarks to the package given by the `target` parameter, in the project at the current working directory. Use the bash tool.

1. Confirm the target exists and identify the language's benchmarking idiom: Go `testing.B`, `pytest-benchmark`, `criterion` for Rust, `vitest bench`/`benchmark.js` for JavaScript.
2. Pick what to benchmark by reading the code, not by benchmarking everything: functions on a request path, functions with loops over caller-supplied input, serialization and parsing, and anything the user names in `target`.
3. Write benchmarks that measure something real: use input sizes that resemble production (and vary them, e.g. 10/1k/100k), keep setup out of the timed region, and make sure the compiler cannot optimize the work away — consume the result.
4. Run them and report the baseline numbers, including allocations where the runtime reports them.
5. Record the baseline in the report so future runs have something to compare against.

Add only benchmark files; do not modify the code under test. Do not commit.
