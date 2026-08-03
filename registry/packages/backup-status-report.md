---
name: backup-status-report
version: 1.0.0
description: Report backup configuration and whether this device is actually being backed up
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the backup posture of the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS report Time Machine: whether it is enabled and on automatic (`tmutil destinationinfo`, `defaults read /Library/Preferences/com.apple.TimeMachine`), the configured destinations and whether they are currently reachable, the latest backup (`tmutil latestbackup`) and its age, the number of retained backups (`tmutil listbackups`), and the exclusion list — an exclusion covering a working directory is a silent gap.
3. On Linux look for the mechanisms actually in use: restic, borg, duplicity, or rsync invoked from a systemd timer or cron entry, plus any snapshot mechanism (btrfs/zfs). Report the schedule, the last successful run from the logs, and the destination.
4. On both, check iCloud Drive / cloud sync state and be explicit that file sync is not a backup — it propagates deletions and ransomware just as faithfully as it propagates edits.
5. Report: is a backup configured, when did it last succeed, how much data does it cover, what is excluded, and has a restore ever been tested. Lead with the gap between the last successful backup and now, since a backup that silently stopped three months ago is the most common finding here.

Read-only: start no backup, change no setting, and restore nothing.
