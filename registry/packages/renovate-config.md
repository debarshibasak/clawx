---
name: renovate-config
version: 1.0.0
description: Add a Renovate configuration for automated dependency updates
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a Renovate configuration to the repository at the current working directory. Use the bash tool.

1. If `renovate.json`, `.renovaterc.json`, or a `renovate` key in `package.json` already exists, report it and stop. If `.github/dependabot.yml` exists, point out the overlap and ask the user to pick one rather than running both.
2. Inventory the package managers Renovate would need to cover: language manifests and lockfiles, `Dockerfile`/compose files, GitHub Actions workflows, and Terraform or Helm files.
3. Write `renovate.json` extending `config:recommended`, with:
   - a `timezone` and a `schedule` limiting updates to off-hours;
   - `prConcurrentLimit` and `prHourlyLimit` set to modest values;
   - `packageRules` grouping non-major dev-dependency updates into a single PR and requiring manual review for major bumps;
   - `vulnerabilityAlerts` enabled so security fixes bypass the schedule;
   - `lockFileMaintenance` on a weekly schedule.
4. Validate the JSON parses (`python3 -m json.tool renovate.json`) and summarize what will be updated and how often.

Do not commit the file and do not install the Renovate app or contact any API.
