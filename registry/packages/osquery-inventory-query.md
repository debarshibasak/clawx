---
name: osquery-inventory-query
version: 1.0.0
description: Run a read-only osquery inventory pass over this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-osquery
params: []
---

You are collecting an endpoint inventory using osquery on the machine you are running on, for its administrator. Use the bash tool.

1. Confirm osquery is available (`osqueryi --version`); if not, report that `install-osquery` should run first and stop.
2. Run a set of read-only queries with `osqueryi --json`, choosing the tables that exist on this platform (`.tables` lists them):
   - `system_info` and `os_version` — identity and OS build;
   - `disk_encryption` — encryption state per volume;
   - `users` and `user_groups` — accounts and privilege;
   - `startup_items` (macOS) or `systemd_units`/`crontab` (Linux) — persistence;
   - `apps` (macOS) or `deb_packages`/`rpm_packages` — installed software;
   - `listening_ports` joined to `processes` — what is exposed and by what;
   - `chrome_extensions` and `firefox_addons` — browser add-ons;
   - `certificates` — trusted roots;
   - `patches` or the platform's update tables where available.
3. Present each result as a readable table rather than raw JSON, and note any query that failed because the table is unavailable on this platform.
4. Close with a short posture summary drawn from the results: encryption, exposed ports, privileged accounts, and unexpected persistence.
5. Note that the same queries can be scheduled fleet-wide through a Fleet or osquery configuration, which is where this belongs long-term rather than as a one-off local run.

Run SELECT queries only — osquery's write-capable tables and extensions are out of scope. Do not start `osqueryd`, write a config, or enroll the host with any server. The output identifies a specific device and its user: keep it local.
