---
name: password-policy-audit
version: 1.0.0
description: Audit local password, screen lock, and login window policy on this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the local authentication policy of the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS collect: the account policy (`pwpolicy getaccountpolicies`, and per-user with `-u`), screen lock state and delay (`sysadminctl -screenLock status`, and the `askForPassword`/`askForPasswordDelay` screensaver preferences), the screensaver idle time, automatic login (`defaults read /Library/Preferences/com.apple.loginwindow autoLoginUser`), whether the guest account is enabled, whether password hints are shown, the login window user list setting, and whether Touch ID is configured for unlock.
3. On Linux collect: `/etc/login.defs` aging settings, the pam_pwquality or pam_cracklib configuration, `chage -l` for each interactive account if sudo is available, the desktop screen lock settings, and whether autologin is configured in the display manager.
4. Report each control with its current value, the baseline value a typical policy expects, and whether it passes. Where a configuration profile is enforcing the setting, say so — a locally-set value that MDM does not enforce reverts as soon as someone changes it.
5. Lead the findings with automatic login enabled and screen lock disabled, which together defeat every other control on this list, then the weaker password requirements.

Read-only: set no policy, change no password, and enable or disable nothing. Never read, print, or attempt to crack any password hash — if you encounter hash material, report only that the file was inspected.
