---
name: loc-report
version: 1.0.0
description: Report lines of code by language and largest files in the repository
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are producing a read-only size report of the repository at the current working directory. Use the bash tool with read-only commands.

1. If `tokei` or `cloc` is installed, use it for a per-language breakdown; otherwise approximate with `git ls-files` piped through `wc -l`, grouped by extension.
2. List the ten largest tracked source files by line count, excluding vendored, generated, and lockfile paths — call out anything that looks generated.
3. Print totals: files, code lines, and (when the tool reports them) comment and blank lines.
4. Close with one observation about the repository's shape (e.g. a surprisingly large file or an unusually heavy directory).

Modify nothing.
