---
name: launch-agents-audit
version: 1.0.0
description: Audit LaunchAgents, LaunchDaemons, and systemd units for persistence and privilege risks
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the background service definitions on the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS enumerate the plists in `/Library/LaunchDaemons`, `/Library/LaunchAgents`, and `~/Library/LaunchAgents` (skip `/System/Library`, which is Apple's and SIP-protected), and cross-reference with `launchctl list` for what is actually loaded. For each: label, program and arguments, `RunAtLoad`/`KeepAlive`/`StartInterval`, the user it runs as, and the code signature of the target binary.
3. On Linux enumerate enabled system and user units (`systemctl list-unit-files --state=enabled`), timers (`systemctl list-timers --all`), cron entries (`crontab -l`, `/etc/cron.*`), and `/etc/rc.local`. For each: `ExecStart`, `User`, and the ownership and permissions of the executable.
4. Audit for the problems that matter:
   - a root-level daemon whose executable or plist is writable by a non-root user — that is a direct privilege escalation path, and it is the finding to lead with;
   - services running as root that have no need to;
   - unsigned or ad-hoc-signed binaries, and executables in `/tmp`, `/var/tmp`, or a user's home directory;
   - orphaned definitions pointing at binaries that no longer exist;
   - anything scheduled to run very frequently.
5. Report each with the file, the target binary, its ownership and mode, the risk, and the remediation the administrator would apply.

Read-only: `launchctl unload`, `systemctl disable`, file deletion, and permission changes are all out of scope. Report; let a human act.
