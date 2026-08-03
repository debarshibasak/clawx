---
name: eslint-setup
version: 1.0.0
description: Add ESLint with a flat config to a JavaScript or TypeScript project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding ESLint to the Node.js project in the current working directory. Use the bash tool.

1. Confirm `package.json` exists; if not, stop and report that this is not a Node.js project.
2. If ESLint is already configured (`eslint.config.*` or `.eslintrc*` present, or an `eslint` devDependency), report what exists and stop.
3. Detect the package manager from lockfiles (`pnpm-lock.yaml`, `yarn.lock`, `bun.lockb`, else npm) and install dev dependencies: `eslint` and `@eslint/js`; add `typescript-eslint` too if the project uses TypeScript (`tsconfig.json` present).
4. Write a flat `eslint.config.mjs` using the recommended configs for the detected language, with `ignores` for build output directories.
5. Add a `lint` script (`eslint .`) to `package.json`.
6. Run the new `lint` script once and report the result — do not fix reported issues, that is the user's call.
