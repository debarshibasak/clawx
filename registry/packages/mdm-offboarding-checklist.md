---
name: mdm-offboarding-checklist
version: 1.0.0
description: Generate a device offboarding and return checklist for a departing user
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing a device offboarding checklist for the administrator, grounded in what is actually on the machine you are running on. Use the bash tool with read-only commands.

1. Inventory what offboarding has to account for: local user accounts and which hold admin or secure-token status, disk encryption state and where the recovery key is escrowed, MDM enrollment and which server manages the device, installed management agents, cloud accounts signed in at the OS level (iCloud, Google, Microsoft), SSH keys and cloud CLI credential files present on disk (report their paths, never their contents), and backup status.
2. Write `docs/device-offboarding.md` as an ordered checklist covering: account and session revocation at the identity provider first, credential and key rotation for anything the departing user held, data preservation (what to back up before wiping, and where), Activation Lock / Find My status which must be cleared before a wipe or the device is unusable, MDM record handling, the wipe itself, and re-enrollment.
3. Put the irreversible steps in their own clearly marked section, each with its prerequisite — wiping a Mac whose Activation Lock is still tied to a personal Apple ID produces a brick, and erasing before data preservation is not recoverable.
4. Include the verification step for each item: how the administrator confirms it actually happened.
5. Note which steps need physical possession of the device and which can be done remotely through the MDM.

Produce a document only. Do not sign anyone out, revoke anything, remove an account, erase a disk, or send any MDM command — this package writes the plan that a human then executes deliberately.
