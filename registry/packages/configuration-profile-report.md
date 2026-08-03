---
name: configuration-profile-report
version: 1.0.0
description: Inventory the macOS configuration profiles installed on this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are inventorying the configuration profiles installed on the macOS device you are running on, for its administrator. Use the bash tool with read-only commands.

1. Confirm the platform is macOS (`uname -s` returns `Darwin`); if not, stop and report that configuration profiles are a macOS mechanism.
2. Enumerate the profiles:
   - `profiles list -all` and `sudo profiles show -all` for user and device profiles;
   - `system_profiler SPConfigurationProfileDataType` for the structured view including payload contents.
3. For each profile report: display name, identifier, organization, whether it is installed at the user or device level, whether it is removable, its signing status, and the payload domains it configures.
4. Then summarize what the profiles actually *do*, grouped by domain — restrictions, password policy, software update deferral, FileVault escrow, certificates, Wi-Fi/VPN, kernel and system extensions, privacy (PPPC) grants, login items, browser policy.
5. Flag the things worth an administrator's attention: profiles that grant PPPC access to accessibility or full-disk access, root certificates installed by a profile, restrictions that conflict with each other, expired certificate payloads, and any removable profile enforcing a security control (a removable security profile is not an enforced control).

Read-only: install nothing, remove nothing. Never print certificate private material or Wi-Fi/VPN pre-shared keys — name the payload and its type instead.
