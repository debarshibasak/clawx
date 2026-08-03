---
name: device-inventory-report
version: 1.0.0
description: Collect a hardware, OS, and storage inventory record for this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are collecting an asset inventory record for the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS collect: `system_profiler SPHardwareDataType` (model identifier, chip, cores, memory, serial number, hardware UUID), `sw_vers` (OS name, version, build), `system_profiler SPStorageDataType` and `df -h` (disks, capacity, free space, encryption), `system_profiler SPPowerDataType` (battery cycle count and condition on laptops), `networksetup -listallhardwareports` (interfaces and MAC addresses), and the device name (`scutil --get ComputerName`).
3. On Linux collect: `hostnamectl`, `lscpu`, `free -h`, `lsblk`, `ip -br link`, and `sudo dmidecode -t system` for the manufacturer, model, and serial if sudo is available.
4. Report as a single asset record: device name, serial, model, chip/CPU, memory, storage total and free, OS version and build, uptime, primary MAC, battery health, and last boot time.
5. Add an assessment section: whether the OS is a supported release, whether free space is low enough to block OS updates (macOS updates need meaningful headroom), and whether the hardware is old enough that its OS support window is a planning concern.

Read-only: change nothing. Serial numbers, hardware UUIDs, and MAC addresses uniquely identify a device and its owner — present them in the local report only, and do not upload the record anywhere.
