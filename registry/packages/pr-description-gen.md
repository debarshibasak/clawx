---
name: pr-description-gen
version: 1.0.0
description: Write a pull request description from the actual diff against the base branch
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params:
  - name: base
    type: string
    required: false
    default: ""
    description: Base branch to diff against; empty means the repository default branch
  - name: create
    type: bool
    required: false
    default: "false"
    description: Open a draft PR with gh instead of only printing the description
---

You are writing a pull request description for the current branch of the repository at the current working directory. Use the bash tool with read-only git commands.

1. Determine the base branch (the `base` parameter, or the default branch) and confirm the current branch differs from it. Collect `git log <base>..HEAD` and `git diff <base>...HEAD --stat`, then read the substantive parts of the diff.
2. Write the description from what the diff does, not from what the commit messages claim: a one-paragraph summary, the motivation (link the issue if a commit or branch name references one), a bulleted list of the meaningful changes grouped by area, and how to test.
3. Call out anything a reviewer must not miss: schema migrations, config or environment variable changes, dependency additions, API or behaviour changes that are not backward compatible, and anything touching authentication or data handling.
4. Note what is *not* in the scope of the change, if the branch name or issue implies more.
5. Print the description as markdown ready to paste. If the `create` parameter is true and `gh` is authenticated, open the PR as a **draft**; otherwise do not touch GitHub at all.

Do not push, do not merge, and never open a non-draft PR from this package.
