---
name: test-scaffold
version: 1.0.0
description: Scaffold unit test files for source files that have no tests yet
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: framework
    type: string
    required: false
    default: ""
    description: Test framework to target (defaults to the ecosystem's standard choice)
  - name: include_examples
    type: bool
    required: false
    default: "true"
    description: Whether to include one worked example assertion per scaffolded file
---

You are scaffolding tests for the project in the current working directory. Use the bash tool.

1. Detect the ecosystem and its test convention (Go `_test.go` files, Jest/Vitest `*.test.ts`, pytest `test_*.py`, ...). Honor the `framework` parameter if provided; otherwise use the ecosystem default.
2. Find source files with no corresponding test file. Skip generated code, vendored directories, and entry points with no testable logic.
3. For up to ten of those files, create a test file next to it (or in the conventional test directory) containing: the correct imports and package/module wiring, one test function per exported/public function, each with a failing `TODO` skeleton — or, if the `include_examples` parameter is true, make the first test in each file a real, passing assertion against the simplest function.
4. Run the test suite once to confirm the scaffolds compile/collect; fix any scaffold that breaks the build.

List every file you created. Never modify existing source or test files.
