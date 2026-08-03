---
name: endpoint-hardening-plan
version: 1.0.0
description: Produce a prioritized hardening plan for this device from its current state
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing an endpoint hardening plan for the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Audit the current state first — disk encryption, firewall, screen lock and password policy, OS patch level and update settings, local admin accounts, startup items, listening services, browser extensions, trusted certificate roots, and backup — using the same read-only commands the individual audit packages use. A hardening plan written without measuring the starting point is a generic checklist, which is worth very little.
2. Compare against a recognized baseline (CIS Benchmarks for the platform, or the organization's own if one is present in the repository) and record, per control: current value, target value, and the gap.
3. Write `docs/hardening-plan.md` with the gaps ordered by risk reduction per unit of disruption. For each item give: the control, why it matters here specifically, the exact command or configuration profile that implements it, how to verify afterwards, the user-visible impact, and how to roll it back.
4. Separate the items into what a user can safely apply on their own machine, what needs administrator rights, and what should be enforced centrally through MDM so it does not drift back.
5. Be honest about the trade-offs — full-disk encryption without escrowed keys risks data loss, application allowlisting breaks workflows, and aggressive screen locks get worked around. A plan that ignores the cost gets abandoned.

Produce the plan only: apply no change, enable nothing, and modify no setting on this device.
