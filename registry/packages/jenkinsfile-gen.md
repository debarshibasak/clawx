---
name: jenkinsfile-gen
version: 1.0.0
description: Generate a declarative Jenkinsfile for the current project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are adding a declarative Jenkins pipeline to the project at the current working directory. Use the bash tool.

1. If a `Jenkinsfile` already exists, report its stages and stop.
2. Detect the ecosystem and the real build, test, and lint commands (check `Makefile`, `package.json` scripts, or `justfile` before guessing).
3. Write a declarative `Jenkinsfile` with:
   - an `agent` block using a docker image appropriate to the ecosystem;
   - `options` setting a build timeout and `buildDiscarder`;
   - `stages` for Checkout, Build, Test, and Lint;
   - a `post` section that always archives test reports (`junit` where the test runner can emit JUnit XML) and reports failure.
4. Reference any credential through `withCredentials` and a credential ID placeholder — never inline a token or password.
5. Run the build, test, and lint commands locally and report their results.

Do not commit the Jenkinsfile and do not contact a Jenkins server.
