---
name: integration-test-scaffold
version: 1.0.0
description: Scaffold integration tests that exercise the service against real dependencies
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding integration tests to the project at the current working directory. Use the bash tool.

1. Map what the service integrates with — database, cache, queue, external HTTP APIs — and how tests are meant to reach them today (existing fixtures, compose files, testcontainers, or nothing).
2. Choose the mechanism the project can actually run in CI: testcontainers where a library exists for the language, otherwise a compose file the test setup starts, otherwise environment-variable-configured endpoints with a skip when unset. State the choice and why.
3. Write integration tests, tagged or marked so they are separable from unit tests (Go build tag `integration`, `pytest.mark.integration`, a separate jest project), covering the paths that only break when the real dependency is involved: schema/migration compatibility, transaction and rollback behaviour, connection failure handling, and serialization round-trips.
4. Never point tests at a shared or production system: every dependency must be ephemeral and local, and the tests must clean up after themselves.
5. Run the suite and report results, plus the exact command to run integration tests separately.

Do not modify production code to make tests pass, and do not commit.
