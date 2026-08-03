---
name: api-surface-report
version: 1.0.0
description: Inventory the public API surface and flag what should not be public
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a read-only inventory of the public API surface of the project at the current working directory. Use the bash tool.

1. Enumerate every exported symbol per package/module: functions, types, methods, constants, and variables. For a service, also enumerate the HTTP or gRPC endpoints, and for a CLI, the commands and flags.
2. For each exported symbol, count external references (from other packages in this repo, and from tests). Symbols exported but referenced only from their own package are the interesting ones.
3. Flag surface that probably should not be public: exported mutable package-level variables, types whose fields are all exported for no reason, functions that expose internal representations, and anything undocumented but exported.
4. Produce the report as a table per package, then a summary: total exported symbols, how many are used externally, and the ten strongest candidates for unexporting.
5. If the project is a published library, note that unexporting is a breaking change and should be timed with a major version.

Report only — change no visibility.
