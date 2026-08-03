---
name: accessibility-audit
version: 1.0.0
description: Audit the web UI source for accessibility problems
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the accessibility of the web UI at the current working directory. Use the bash tool with read-only commands.

1. Find the UI source: templates, components, or static HTML. Identify the framework so you read the right idiom for attributes and event handlers.
2. Audit for the failures that actually block people:
   - images without `alt` (and decorative images that should have `alt=""`);
   - form inputs with no associated `<label>`, and error messages not linked with `aria-describedby`;
   - interactive behaviour on non-interactive elements — a `div` with `onClick` and no `role`, `tabindex`, or keyboard handler;
   - heading structure that skips levels, and pages with no `h1`;
   - `aria-*` attributes that are misused, invalid, or duplicating native semantics;
   - focus handling in modals and menus: no focus trap, no restore on close, and `outline: none` with no replacement focus style;
   - color contrast in the stylesheet, where the values are static enough to check;
   - missing `lang` on `<html>`, and `<button>`s whose only content is an unlabelled icon.
3. Map each finding to the WCAG success criterion it fails, with severity based on whether it blocks a task or merely degrades it.
4. Give the concrete fix in the project's own idiom, and note which findings need a real screen-reader or contrast tool to confirm.

Report only — change no markup. Static analysis catches a meaningful share of issues, not all of them; say so.
