---
name: circular-dependency-finder
version: 1.0.0
description: Detect import cycles and report how to break them
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are looking for circular dependencies in the project at the current working directory. Use the bash tool with read-only commands.

1. Build the import graph for the language in use: `go list -deps`/`go mod graph` for Go, `madge --circular` for JavaScript/TypeScript, `pydeps` or an AST walk of imports for Python, `cargo modules` for Rust. Where no tool exists, parse the import statements yourself and build the graph.
2. Report every cycle found, as the full path of modules around the loop.
3. For each cycle, identify the edge that is easiest to remove and say how: extracting a shared interface or type, inverting the dependency, moving a shared helper into a leaf package, or splitting an over-broad module.
4. Also flag near-cycles — modules with a mutual dependency at the file level even where the package graph is acyclic — since those become cycles at the next refactor.

Report only — change no imports.
