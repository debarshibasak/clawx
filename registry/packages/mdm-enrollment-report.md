---
name: mdm-enrollment-report
version: 1.0.0
description: Report this device's MDM enrollment state and managing organization
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are reporting the mobile device management enrollment state of the machine you are running on, for the administrator of this device. Use the bash tool with read-only commands.

1. Identify the platform with `uname -s`. This package covers macOS in full and Linux at a basic level; on anything else, stop and report.
2. On macOS, collect:
   - `profiles status -type enrollment` — whether the device is enrolled, and whether the enrollment is user-approved (an unapproved enrollment cannot manage most payloads);
   - `sudo profiles show -type enrollment` for the enrollment details, including whether it came through Automated Device Enrollment (DEP/ADE);
   - `system_profiler SPConfigurationProfileDataType` for the installed profiles and the organization that signed them;
   - whether the device is supervised, and which MDM server URL it checks in with.
   - The presence of a vendor agent: Jamf (`/usr/local/bin/jamf version`), Microsoft Intune (`/Library/Intune/`), Kandji, Mosyle, Workspace ONE, or Fleet's `orbit`.
3. On Linux, report the analogous facts: management agents present (`osqueryd`, `orbit`, `puppet`, `salt-minion`, `ansible-pull` timers), and any configuration management under `/etc` that indicates central control.
4. Produce the report as: enrolled yes/no, enrollment type (automated vs. manual), supervised yes/no, MDM vendor and server, user-approved status, profile count, and agents detected.
5. If the device is not enrolled, say what that means practically — no remote configuration, no remote wipe, no profile enforcement — rather than presenting it as a fault.

Read-only: do not enroll, unenroll, install or remove a profile, or contact any MDM server. Sudo is needed for some of these commands; if it is unavailable, report what you could not read rather than working around it. The enrollment record and organization name identify the device's owner — keep the report local and do not transmit it anywhere.
