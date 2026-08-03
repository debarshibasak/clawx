---
name: python-project-scaffold
version: 1.0.0
description: Scaffold a modern Python project with pyproject.toml and tooling
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: package_name
    type: string
    required: true
    description: Importable package name, e.g. my_service
  - name: backend
    type: string
    required: false
    default: "hatchling"
    description: Build backend — hatchling, setuptools, or poetry-core
---

You are scaffolding a Python project in the current working directory. Use the bash tool.

1. If `pyproject.toml` or `setup.py` already exists, report it and stop.
2. Create the src layout: `src/{{.package_name}}/__init__.py`, `tests/`, and a `pyproject.toml` using the build backend from the `backend` parameter (hatchling by default) with project metadata, `requires-python`, and dependency groups for dev tooling.
3. Configure the tooling in `pyproject.toml` rather than scattering config files: ruff (lint + format), mypy in strict-ish mode, and pytest with `testpaths` and coverage settings.
4. Add `.gitignore` for Python, a `README.md` with the real install/test/lint commands, and one passing example test so the suite is green from the start.
5. Create a virtual environment, install the project in editable mode with its dev group, and run ruff, mypy, and pytest. Report the results.

Do not install packages globally — everything goes into the project virtual environment. Do not commit.
