---
name: filevault-status-report
version: 1.0.0
description: Report FileVault disk encryption status and recovery key escrow
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are reporting the disk encryption posture of the macOS device you are running on, for its administrator. Use the bash tool with read-only commands.

1. Confirm the platform is macOS; if not, stop and report (the Linux equivalent lives in `device-compliance-report`).
2. Collect: `fdesetup status` (on, off, or encryption in progress with percentage), `sudo fdesetup list` (which users are enabled to unlock the disk), `diskutil apfs list` (volume encryption state), whether an institutional recovery key is configured (`sudo fdesetup hasinstitutionalrecoverykey`), and whether a personal recovery key exists.
3. Check escrow: look for an MDM profile with an `com.apple.security.FDERecoveryKeyEscrow` payload, which is what makes a recovery key retrievable by the organization rather than lost with the user.
4. Also report secure token status per user (`sysadminctl -secureTokenStatus <user>`), since a user without a secure token cannot unlock the disk regardless of FileVault being on.
5. Report the state plainly and, where encryption is off or escrow is missing, say exactly what that costs: a lost or stolen device with unencrypted storage is a data breach, and an encrypted device with no escrowed key is unrecoverable if the user forgets their password or leaves.

Read-only: never enable or disable FileVault, and never issue, rotate, or display a recovery key. If you encounter recovery key material, report only that it exists.
