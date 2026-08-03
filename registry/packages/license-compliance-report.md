---
name: license-compliance-report
version: 1.0.0
description: Inventory dependency licenses and flag obligations and conflicts
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a license inventory for the project at the current working directory. Use the bash tool.

1. Determine the project's own license from `LICENSE`/`COPYING` and the manifest metadata.
2. Enumerate every dependency and its license using the ecosystem's tooling (`go-licenses report`, `pip-licenses`, `license-checker` for npm, `cargo-license`), separating direct from transitive dependencies.
3. Group by license family: permissive (MIT/BSD/Apache-2.0), weak copyleft (MPL/LGPL), strong copyleft (GPL/AGPL), source-available or non-commercial, and unknown/missing.
4. Flag the things that need a decision: copyleft licenses incompatible with how this project is distributed, dependencies with no license at all, Apache-2.0 dependencies whose NOTICE obligations apply, and any license that changed between the installed version and the latest.
5. Produce the report as a table plus a short obligations summary — attribution files, source-offer requirements, and what a redistribution would need to include.

This is an inventory, not legal advice: say plainly that a lawyer should review anything in the copyleft or unknown buckets. Report only, and change nothing.
