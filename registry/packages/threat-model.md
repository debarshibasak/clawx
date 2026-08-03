---
name: threat-model
version: 1.0.0
description: Produce a STRIDE threat model for the system in this repository
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a threat model for the system at the current working directory. Use the bash tool with read-only commands.

1. Establish the system's real shape before theorizing: entry points (HTTP routes, queues, cron jobs, CLI), the data stores and what they hold, external services called, the authentication boundary, and where the code runs (deployment manifests, IaC).
2. Draw the trust boundaries as a Mermaid diagram — internet → edge, edge → service, service → data store, service → third party — showing what crosses each.
3. Work through STRIDE per boundary and per asset: Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation of privilege. For each threat, cite the specific route, handler, or resource it applies to — a generic threat list that could describe any system is worthless.
4. Rate each threat by likelihood and impact, and record the mitigation already present in the code (with the file where it lives) or absent.
5. Write `docs/threat-model.md` with the diagram, the threat table, and a prioritized list of the gaps worth closing first.

Report and document only: exploit nothing, scan nothing, and touch no running system.
