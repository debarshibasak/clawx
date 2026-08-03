---
name: mdm-profile-gen
version: 1.0.0
description: Generate an unsigned .mobileconfig configuration profile for review and MDM upload
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: payload
    type: string
    required: true
    description: What the profile should configure, e.g. 'require screen lock after 5 minutes'
  - name: identifier_prefix
    type: string
    required: false
    default: "com.example.mdm"
    description: Reverse-DNS prefix for PayloadIdentifier values
  - name: scope
    type: string
    required: false
    default: "System"
    description: PayloadScope — System (device) or User
---

You are drafting a macOS configuration profile for the administrator to review and upload to their MDM. Use the bash tool.

1. Read the `payload` parameter to determine what the profile should configure — for example a screen-lock policy, password policy, software update deferral, firewall settings, or a managed browser preference. If it is ambiguous, ask for the specific setting rather than guessing at a security policy.
2. Look up the correct payload domain and keys for that setting (for example `com.apple.screensaver`, `com.apple.mobiledevice.passwordpolicy`, `com.apple.SoftwareUpdate`, `com.apple.security.firewall`) and use only documented keys. Do not invent key names — a profile with an unknown key silently does nothing, which is worse than no profile.
3. Write `<name>.mobileconfig` as a plist with: a top-level `PayloadType` of `Configuration`, `PayloadIdentifier` built from the `identifier_prefix` parameter, `PayloadUUID` values generated with `uuidgen` (a distinct one per payload and for the top level), `PayloadVersion: 1`, `PayloadScope` from the `scope` parameter, `PayloadDisplayName`, `PayloadOrganization`, `PayloadRemovalDisallowed` set true for security settings, and the payload dictionary itself.
4. Validate it: `plutil -lint <name>.mobileconfig`, and print the file so every enforced setting is visible before anyone deploys it.
5. Document, in the report, exactly which settings this enforces, what a user will experience once it applies, and how to reverse it.

Generate the file only. Do not install it (`profiles install` or double-clicking), do not sign it, and do not upload it to any MDM — a profile takes effect on every device it reaches, so deployment is a reviewed, staged decision. Never put a password, certificate, or pre-shared key into the generated profile; leave a clearly marked placeholder.
