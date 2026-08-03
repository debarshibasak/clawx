---
name: user-accounts-audit
version: 1.0.0
description: Audit local user accounts, admin rights, and SSH access on this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the local accounts on the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS enumerate real accounts (`dscl . list /Users UniqueID` filtered to UID ≥ 500), and for each report: full name, UID, shell, home directory, admin group membership (`dscl . -read /Groups/admin GroupMembership`), secure token status (`sysadminctl -secureTokenStatus`), and last login (`last -1 <user>`). Also report whether the root account is enabled and whether the guest account is on.
3. On Linux enumerate accounts with UID ≥ 1000 from `/etc/passwd`, plus every account with UID 0, and report: shell (accounts with a login shell versus `nologin`), sudo or wheel group membership, entries in `/etc/sudoers.d/` — especially `NOPASSWD` rules — password status via `passwd -S` if sudo is available, and last login.
4. On both, inventory SSH access: `~/.ssh/authorized_keys` per account (report the key count, type, and comment — never the key material), and the sshd settings for root login and password authentication.
5. Report findings ordered by risk: unexpected UID-0 accounts, `NOPASSWD` sudo, accounts with admin rights that show no recent login, shared or generic accounts, accounts with no password set, and authorized_keys entries whose owner cannot be identified.

Read-only: create, modify, delete, lock, and unlock nothing; change no group membership. Never print password hashes or private key material.
