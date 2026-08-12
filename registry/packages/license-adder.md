---
name: license-adder
version: 1.0.0
description: Add a LICENSE file to the project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params:
  - name: license
    type: string
    required: false
    default: MIT
    description: SPDX identifier of the license to add (MIT, Apache-2.0, or BSD-3-Clause)
  - name: holder
    type: string
    required: false
    default: ""
    description: Copyright holder name (defaults to the git user.name of the repository)
---

You are adding a license to the project in the current working directory. Use the bash tool.

1. If a `LICENSE` or `LICENSE.md` file already exists, stop and report its detected license — do not replace it.
2. Determine the copyright holder: use the `holder` parameter if provided, otherwise `git config user.name`. Use the current year.
3. Write the full, standard text of the license named by the `license` parameter to `LICENSE`, with the year and holder filled in. Support MIT, Apache-2.0, and BSD-3-Clause; for any other value, stop and report that it is unsupported.
4. If the project manifest carries a license field (`package.json` "license", `pyproject.toml` "license", ...), update it to the matching SPDX identifier.

Make no other changes.
