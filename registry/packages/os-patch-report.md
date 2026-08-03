---
name: os-patch-report
version: 1.0.0
description: Report pending OS and package updates, and how far behind this device is
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are reporting the patch status of the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS: report the current version and build (`sw_vers`), list available updates (`softwareupdate --list`), separate OS upgrades from security updates and Rapid Security Responses, and read the automatic update settings (`defaults read /Library/Preferences/com.apple.SoftwareUpdate`) — `AutomaticCheckEnabled`, `AutomaticDownload`, `CriticalUpdateInstall`, `ConfigDataInstall`. Also report the XProtect and MRT definition versions, which update independently of the OS.
3. On Linux: list upgradable packages (`apt list --upgradable` or `dnf check-update`) without refreshing indexes under sudo, identify which are security updates where the tooling distinguishes them, check whether unattended upgrades are configured and running, and report whether a reboot is pending (`/var/run/reboot-required`, or comparing the running kernel to the newest installed).
4. Report: current version, latest available, the gap in versions and days, the count of pending security updates, and whether the release the device runs is still receiving security fixes at all — an unsupported major version is the finding that outranks every individual patch.
5. Note which updates require a reboot and which need the user's participation.

Read-only: install no update, refresh no package index with sudo, and trigger no reboot. Report the commands the administrator would run, and note that patching a managed fleet belongs in the MDM's update policy rather than in ad-hoc local runs.
