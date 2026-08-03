---
name: performance-hotspot-audit
version: 1.0.0
description: Find likely performance hotspots by reading the code, not guessing
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the project at the current working directory for likely performance problems. Use the bash tool with read-only commands.

1. Find the patterns that reliably cost real time:
   - queries inside loops (N+1) and requests inside loops without batching or concurrency;
   - missing pagination on endpoints or queries that can return unbounded rows;
   - repeated work that could be hoisted or cached, especially inside request handlers;
   - allocations in hot paths — string concatenation in loops, copying large slices/arrays, regexes compiled per call;
   - synchronous I/O on a request path where the result is not needed immediately;
   - missing database indexes for the columns that appear in `WHERE`/`JOIN`/`ORDER BY` in the queries you find.
2. For each finding record file, line, the pattern, and the input size at which it starts to hurt — an O(n²) loop over a 5-element config list is not a bug.
3. If the project has benchmarks or a profiler available, say which specific benchmark or profile would confirm each finding.
4. Rank by expected impact and give the concrete fix for the top five.

Report only — change no code. Claims about performance are only worth making if you can name the measurement that would confirm them, so mark anything you could not verify as a hypothesis.
