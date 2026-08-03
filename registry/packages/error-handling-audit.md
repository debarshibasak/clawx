---
name: error-handling-audit
version: 1.0.0
description: Audit error handling for swallowed, mishandled, and unwrapped errors
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing error handling in the project at the current working directory. Use the bash tool with read-only commands.

1. Identify the language and its error idiom, then search for the failure patterns that matter:
   - errors assigned and discarded (`_ = err`, empty `catch`/`except` blocks, `except: pass`);
   - errors logged and then swallowed, so the caller proceeds as if nothing happened;
   - errors returned with no context added, making a stack impossible to reconstruct;
   - panics, `unwrap()`, `!`, or `os.Exit` in library code that should return an error instead;
   - bare `catch (Exception)` / `except Exception` that hide programmer errors along with expected ones.
2. For each finding, capture file, line, the pattern, and — this is the important part — what actually goes wrong at runtime when this error occurs.
3. Group findings by severity: silent data loss or corruption first, then failures that surface as confusing symptoms elsewhere, then cosmetic issues.
4. Close with the five fixes with the best payoff, each with the concrete replacement.

Report only — change no code.
