---
name: logging-audit
version: 1.0.0
description: Audit logging for consistency, level discipline, and accidental secret exposure
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing logging in the project at the current working directory. Use the bash tool with read-only commands.

1. Inventory the logging setup: which libraries are used (more than one is itself a finding), whether output is structured, where the level is configured, and whether a request/trace ID flows through.
2. Audit the call sites for:
   - **secrets in logs** — passwords, tokens, API keys, full request bodies or headers, and personal data. Report the location and the field name; never print an actual secret value into your report.
   - level misuse — errors logged at info, routine events logged at error, debug logging left on in a hot path;
   - messages with no context (`"failed"` with no identifier), and messages that interpolate rather than attach structured fields;
   - logging inside tight loops that would flood output under load.
3. Summarize counts per level and per module so the noisy areas are visible.
4. Report findings ordered by risk, secrets first, then a short list of concrete changes.

Report only — change no code, and redact anything sensitive you happen to encounter.
