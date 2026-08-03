---
name: mdm-baseline-plan
version: 1.0.0
description: Draft a device management baseline policy for a fleet, grounded in this device's current state
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are drafting an MDM baseline — the set of settings an organization enforces on its managed devices — for the administrator to review. Use the bash tool with read-only commands.

1. Start from reality, not a template: audit the machine you are on for its current posture (disk encryption, firewall, screen lock, OS version and update settings, password policy, admin accounts, installed profiles) so the baseline can be written as a diff from where devices actually are.
2. Draft `docs/mdm-baseline.md` organized by control area: disk encryption and key escrow, screen lock and password policy, OS and application patching, firewall and network, admin rights and local accounts, application allowlisting, browser policy, backup, and logging.
3. For each control state four things: the setting to enforce, the exact payload domain or mechanism that enforces it (configuration profile, MDM command, script, or vendor-specific policy), how to verify it on a device, and the user-visible impact.
4. Tier the controls: **baseline** (every device), **elevated** (devices handling sensitive data), and **explicitly out of scope**, with a sentence of rationale each. A baseline that enforces everything gets exceptions carved into it within a month.
5. Add a rollout plan: pilot group, staged expansion, the exemption process, and the rollback for each control.
6. Note where the baseline depends on capabilities a specific MDM may not have, so it can be adapted rather than silently dropped.

Produce a document only. Enforce nothing, install no profile, change no setting on this device. Flag every place you inferred an organizational policy rather than reading one — those need a human decision.
