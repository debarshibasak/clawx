---
name: installed-apps-inventory
version: 1.0.0
description: Inventory installed applications with versions, sources, and signing status
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are inventorying the software installed on the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS enumerate: `/Applications` and `~/Applications` with each app's version from its `Info.plist`, App Store provenance, Homebrew formulae and casks (`brew list --versions`), and command-line tools in `/usr/local/bin` and `/opt/homebrew/bin`. For each application, check the code signature and notarization (`codesign -dv --verbose=4` and `spctl -a -vv`).
3. On Linux enumerate: `dpkg -l` or `rpm -qa`, plus `snap list`, `flatpak list`, and anything installed under `/opt` or `/usr/local` outside the package manager.
4. Produce the inventory as a table of name, version, install source, and signing/notarization status, sorted by source.
5. Then the analysis, which is the point of the exercise: applications not updated in over a year, applications from an unidentified developer or with a broken signature, software installed outside any package manager (which no update mechanism will ever patch), duplicate installations of the same tool from different sources, and remote access or screen sharing tools, which belong on an administrator's radar.

Read-only: install, update, and remove nothing. An application list describes how a person works — keep the report local.
