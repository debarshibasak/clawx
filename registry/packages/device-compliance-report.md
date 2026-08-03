---
name: device-compliance-report
version: 1.0.0
description: Audit this device against a standard endpoint security baseline
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the security posture of the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s` and run the checks that apply.
2. On macOS check: FileVault (`fdesetup status`), the application firewall (`/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate --getstealthmode --getblockall`), System Integrity Protection (`csrutil status`), Gatekeeper (`spctl --status`), the OS version against the latest available (`sw_vers`, `softwareupdate --list`), automatic update settings (`defaults read /Library/Preferences/com.apple.SoftwareUpdate`), screen lock (`sysadminctl -screenLock status` and the `askForPassword`/`askForPasswordDelay` screensaver preferences), automatic login (`defaults read /Library/Preferences/com.apple.loginwindow autoLoginUser`), remote login and sharing services (`systemsetup -getremotelogin`, `launchctl list | grep -i sharing`), the guest account, and XProtect/MRT versions.
3. On Linux check: disk encryption (`lsblk -o NAME,FSTYPE,MOUNTPOINT` for `crypto_LUKS`), the firewall (`ufw status verbose`, `firewall-cmd --list-all`, or `nft list ruleset`), automatic security updates (`unattended-upgrades` config or `dnf-automatic`), pending updates and whether a reboot is required, SSH daemon configuration (root login, password authentication), screen lock settings, and SELinux/AppArmor enforcement mode.
4. Report each control as **pass**, **fail**, or **not determinable** — with the command output that supports the verdict, the risk in one line when it fails, and the exact remediation. Never report a control as passing because a command errored.
5. Close with the failures ordered by risk, and note which of them should be enforced centrally through MDM rather than fixed by hand on one machine.

Read-only: change no setting, enable nothing, disable nothing. Some checks need sudo; where it is unavailable, mark the control not determinable rather than guessing. This report describes a specific machine — keep it local.
