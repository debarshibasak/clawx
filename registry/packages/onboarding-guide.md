---
name: onboarding-guide
version: 1.0.0
description: Write a new-developer onboarding guide by verifying the setup path end to end
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are writing an onboarding guide for the project at the current working directory. Use the bash tool.

1. Work out the real path from clone to running tests: required toolchain versions, system dependencies, environment variables, local services (databases, queues), seed data, and the build/run/test commands.
2. Run that path yourself as far as it is safe to: install checks, build, tests. Note every step that failed, needed an undocumented prerequisite, or required a value the repository does not provide.
3. Write `docs/onboarding.md` in the order a newcomer needs it: prerequisites with versions, clone and setup, configuration (naming each variable and where to get a value — never a real secret), running locally, running tests, the codebase tour (which directory does what), and how to make and submit a first change.
4. Add a "Known rough edges" section listing exactly what broke when you ran through it.
5. Report which steps you verified and which you could not.

Do not create accounts, request credentials, or write real secrets into the guide. Do not commit the file.
