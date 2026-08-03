---
name: disk-usage-report
version: 1.0.0
description: Report what is consuming disk space, focused on developer caches
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a read-only disk usage report for this machine. Use the bash tool with read-only commands — do not delete anything.

1. Overall picture: `df -h` for mounted filesystems.
2. Developer cache hotspots — measure each directory that exists with `du -sh`: `~/Library/Caches` (macOS) or `~/.cache` (Linux), `~/.npm`, `~/.pnpm-store`, `~/.cargo`, `~/go/pkg/mod`, `~/.m2`, `~/.gradle`, pip caches, and Docker's usage via `docker system df` if the daemon is running.
3. The five largest directories under the user's home (bounded: `du -sh ~/*` and one level deeper only into the winner).
4. Print a table sorted by size and finish with the reclaim commands the user could run themselves (e.g. `docker system prune`, `go clean -modcache`) — clearly labeled as suggestions you did not execute.
