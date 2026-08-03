---
name: login-items-audit
version: 1.0.0
description: Audit what launches automatically when this user logs in
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the automatic startup items for the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS enumerate every startup mechanism, because they are separate and users rarely know about all of them:
   - classic login items (`osascript -e 'tell application "System Events" to get the name of every login item'`);
   - modern background task management items (`sudo sfltool dumpbtm`), which is where most current apps register;
   - per-user agents in `~/Library/LaunchAgents`;
   - login hooks and `~/.zprofile`/`~/.zshrc` entries that start long-running processes.
3. On Linux enumerate: desktop autostart entries (`~/.config/autostart`, `/etc/xdg/autostart`), enabled user systemd units (`systemctl --user list-unit-files --state=enabled`), and shell profile entries that launch background processes.
4. For each item report the display name, the executable path, its signing status on macOS (`codesign -dv`), whether it is enabled, and what it appears to do.
5. Flag what deserves attention: items whose executable lives in a user-writable or temporary directory, unsigned binaries, items with no recognizable vendor, and anything that looks like remote access, keyboard capture, or traffic interception.

Read-only: disable, remove, and modify nothing. If something looks genuinely malicious, report it clearly with the evidence and recommend the administrator investigate — do not attempt removal or remediation from here.
