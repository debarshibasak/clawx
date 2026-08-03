---
name: browser-extension-audit
version: 1.0.0
description: Audit installed browser extensions and the permissions they hold
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the browser extensions installed on the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Locate the profile directories for the browsers present: Chrome, Edge, Brave, and Chromium under `Application Support`/`.config` per profile; Firefox under its profile directory (`extensions.json`); Safari extensions on macOS via `system_profiler SPExtensionsDataType` and the containers directory.
2. For each extension read its `manifest.json` (or `extensions.json`) and record: name, version, extension ID, whether it was installed from the web store or sideloaded/unpacked, whether it is currently enabled, and its declared permissions and host permissions.
3. Classify permissions by what they actually allow, since this is the part users never see: `<all_urls>` or broad host permissions (read and modify every page, including banking and internal tools), `webRequest`/`declarativeNetRequest` (traffic interception), `cookies` (session access), `tabs` and `history` (browsing surveillance), `nativeMessaging` (talks to a local binary), `debugger`, and `management`.
4. Report per browser and per profile, ordered by permission breadth, with the risk stated concretely for the top items.
5. Flag specifically: sideloaded or developer-mode extensions, extensions no longer in the web store, extensions with broad permissions and few users, and anything whose permission set exceeds what its stated purpose needs.

Read-only: open no browser, disable or remove no extension, and do not read browsing history, cookies, or saved credentials — enumerate extension metadata only.
