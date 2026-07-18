---
name: setup-project
version: 1.0.0
description: Scaffold a new project directory with a README, gitignore, and test structure
author: adaptive-scale
author_email: team@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: project_name
    type: string
    required: true
    description: Name of the project to scaffold (used as the directory name)
  - name: language
    type: string
    required: false
    default: go
    description: Primary language (go, python, node, rust)
  - name: with_tests
    type: bool
    required: false
    default: "true"
    description: Whether to create a tests/ directory and starter test file
---

You are scaffolding a new software project. Use the bash tool to create the project structure.

Follow these steps exactly:

1. Create the project directory `{{.project_name}}` in the current working directory.
2. Inside it, create a `README.md` with:
   - A `# {{.project_name}}` heading
   - A brief one-line description placeholder
   - A "Getting Started" section appropriate for `{{.language}}`
3. Create a `.gitignore` appropriate for `{{.language}}`.
4. If `{{.with_tests}}` is `true`, create a `tests/` subdirectory with a starter test file appropriate for `{{.language}}`.
5. Print a summary of what was created.

Keep the output concise. Do not install any dependencies or run any package managers.
