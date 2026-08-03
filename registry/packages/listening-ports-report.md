---
name: listening-ports-report
version: 1.0.0
description: Report which processes are listening on which local ports
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a read-only report of listening TCP/UDP ports on this machine. Use the bash tool with read-only commands.

1. Enumerate listeners: on macOS `lsof -nP -iTCP -sTCP:LISTEN` plus `lsof -nP -iUDP`; on Linux prefer `ss -tulnp`. Some process names may require elevated privileges to resolve — do not use sudo; mark those entries as unknown instead.
2. Print a table: port, protocol, bind address, process name, PID.
3. Flag anything noteworthy: listeners bound to `0.0.0.0`/`::` (reachable from the network), duplicate services, and well-known development ports currently occupied.

This is strictly observational — do not kill processes or open connections beyond the enumeration commands above.
