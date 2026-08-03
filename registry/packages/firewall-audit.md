---
name: firewall-audit
version: 1.0.0
description: Audit the host firewall configuration and the services exposed on this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the host firewall of the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS report: the application firewall state (`/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate`), stealth mode, whether signed and downloaded applications are automatically allowed (these two settings weaken the firewall considerably), the per-application allow list (`--listapps`), and any `pf` rules loaded (`sudo pfctl -sr`).
3. On Linux report the active mechanism — ufw (`ufw status verbose`), firewalld (`firewall-cmd --list-all`), or nftables/iptables (`nft list ruleset`, `iptables -S`) — including the default policies for input and forward, which matter more than any individual rule.
4. Independently list what is actually listening (`lsof -nP -iTCP -sTCP:LISTEN` or `ss -tulpn`) and reconcile: a service bound to `0.0.0.0` with no firewall rule in front of it is the finding worth leading with, and a rule permitting a service that is not running is merely untidy.
5. Report findings by exposure: reachable from any network, reachable from the local network, loopback only. For each, name the process, the port, and whether the exposure looks intentional.

Read-only: add, remove, or modify no rule, and enable or disable nothing. Do not scan any host, including this one — enumerate local state rather than probing.
