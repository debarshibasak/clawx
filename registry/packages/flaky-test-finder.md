---
name: flaky-test-finder
version: 1.0.0
description: Find flaky tests by re-running the suite and inspecting for nondeterminism
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: runs
    type: int
    required: false
    default: "5"
    description: How many times to re-run the suite while hunting for flakes
---

You are hunting for flaky tests in the project at the current working directory. Use the bash tool.

1. Establish the baseline: run the test suite once and record the result and duration. If it fails deterministically, report that and stop — a failing test is not a flaky test.
2. Run the suite the number of times given by the `runs` parameter, with a different random seed or test order each time where the runner supports it (`go test -count=N -shuffle=on`, `pytest -p no:randomly`/`pytest-randomly`, `jest --runInBand` vs. parallel). Record which tests fail in which runs.
3. Independently, read the suite for the usual causes of flakiness: reliance on wall-clock time or `sleep`, shared mutable state between tests, dependence on map/dict iteration order, real network or filesystem access, unseeded randomness, and tests that assume execution order.
4. Report each suspect test with its failure rate across runs, the suspected cause, and the fix. Separate confirmed flakes (failed at least once) from static suspicions.
5. Note the total wall-clock cost of the repeated runs.

Report only — do not modify, skip, or quarantine any test.
