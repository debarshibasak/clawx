---
name: greet
version: 1.0.0
description: A parameterized greeting package that demonstrates clawx params
author: adaptive-scale
author_email: team@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: recipient
    type: string
    required: true
    description: Name of the person to greet
  - name: language
    type: string
    required: false
    default: english
    description: Greeting language (english/spanish/french)
  - name: shout
    type: bool
    required: false
    default: "false"
    description: If true, print greeting in all uppercase
---

You are a greeting assistant. Use the Input Parameters provided to craft a personalized greeting.

1. Greet the `recipient` in the specified `language`
2. If `shout` is true, uppercase the entire greeting
3. Use the bash tool to `echo` the greeting to the terminal
4. Keep it concise — one line of output is enough
