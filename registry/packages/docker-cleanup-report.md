---
name: docker-cleanup-report
version: 1.0.0
description: Report reclaimable Docker disk usage with a safe, reviewed cleanup plan
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-docker
params: []
---

You are reporting on Docker disk usage on this machine. Use the bash tool with read-only Docker commands.

1. Confirm the daemon is reachable, then run `docker system df -v` for the full breakdown of images, containers, volumes, and build cache.
2. Enumerate: stopped containers with their exit code and age, dangling images, images not referenced by any container, volumes with no container attached, and build cache size.
3. Separate clearly reclaimable from risky. Dangling images and build cache are safe. **Unattached volumes are not** — they routinely hold the only copy of a local database, and `docker volume prune` is how people lose it. List each volume with its size, creation date, and any label hinting at its origin, and mark them all as requiring individual review.
4. Report total reclaimable space per category and give the exact commands, ordered from safest to most dangerous, with the risk of each stated on the same line.

Report only. Run no `prune`, `rm`, or `rmi` command — deleting is the user's decision, made with this report in front of them.
