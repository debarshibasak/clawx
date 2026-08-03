---
name: auth-flow-audit
version: 1.0.0
description: Audit the authentication and authorization implementation for gaps
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing authentication and authorization in the project at the current working directory. Use the bash tool with read-only commands.

1. Map the flow first: how a user authenticates, what the credential is (session cookie, JWT, API key), where it is stored and validated, how it expires, and how it is refreshed or revoked.
2. Audit authentication for: password hashing algorithm and parameters (bcrypt/argon2 with a sane cost vs. anything faster), JWT verification that actually checks signature, algorithm, expiry, issuer, and audience, secrets loaded from configuration rather than hardcoded, rate limiting on login and reset endpoints, and account enumeration through differing error messages or timing.
3. Audit authorization endpoint by endpoint: list every route and the check that guards it. The findings that matter are routes with no check at all, checks that verify authentication but not ownership (IDOR — `/orders/{id}` readable by any logged-in user), and role checks done in the UI but not the API.
4. Check session handling: fixation on privilege change, logout that actually invalidates server-side, and cookie flags.
5. Report each finding with the route or function, what an attacker can do with it, and the fix. Lead with anything that lets one user read or modify another's data.

Report only — change no code, do not attempt any exploit, and do not test against a running or deployed system.
