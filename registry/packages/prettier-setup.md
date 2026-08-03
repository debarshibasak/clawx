---
name: prettier-setup
version: 1.0.0
description: Add Prettier code formatting to a Node.js project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding Prettier to the Node.js project in the current working directory. Use the bash tool.

1. Confirm `package.json` exists; if not, stop and report that this is not a Node.js project.
2. If Prettier is already configured (any `.prettierrc*` / `prettier.config.*` file or a `prettier` key in `package.json`), report what exists and stop.
3. Detect the package manager from lockfiles and install `prettier` as a dev dependency.
4. Write a minimal `.prettierrc.json` (empty object is fine — defaults are the point of Prettier) and a `.prettierignore` covering build output and lockfiles.
5. Add a `format` script (`prettier --write .`) and a `format:check` script (`prettier --check .`) to `package.json`.
6. Run `format:check` once and report how many files would be reformatted — do not reformat the codebase unless the user asked for that.
