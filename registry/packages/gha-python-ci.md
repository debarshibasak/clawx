---
name: gha-python-ci
version: 1.0.0
description: Add a GitHub Actions CI workflow for a Python project (lint, type-check, test)
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a GitHub Actions CI workflow to the Python project at the current working directory. Use the bash tool.

1. Confirm this is a Python project (`pyproject.toml`, `setup.py`, `requirements.txt`, or `tox.ini`); if not, stop and report. If `.github/workflows/` already contains a workflow that tests the project, report it and stop.
2. Work out the supported Python versions (from `requires-python`, classifiers, or a `.python-version` file) and the dependency manager in use (pip, poetry, uv, or pdm). Detect which of ruff, flake8, black, and mypy the project already configures — do not introduce a tool the project does not use.
3. Write `.github/workflows/ci.yml` triggered on `push` to the default branch and on `pull_request`, with a matrix over the supported Python versions that checks out the code, sets up Python via `actions/setup-python` with dependency caching, installs the project, then runs the detected lint, type-check, and test commands.
4. Run the same commands locally now and report their results, so the user knows whether the first CI run will be green.

Do not commit the workflow, and do not add new lint or type-check tools to the project as a side effect.
