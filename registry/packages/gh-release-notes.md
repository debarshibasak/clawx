---
name: gh-release-notes
version: 1.0.0
description: Draft GitHub release notes for a tag using the gh CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required:
  - GITHUB_TOKEN
depends_on:
  - install-gh-cli
  - install-git
params:
  - name: tag
    type: string
    required: true
    description: The git tag to draft release notes for, e.g. v1.4.0
---

You are drafting GitHub release notes for the repository in the current working directory. Use the bash tool. The `GITHUB_TOKEN` environment variable is set for `gh` authentication.

1. Verify `gh` is installed and authenticated (`gh auth status`), the tag from the `tag` parameter exists locally, and the repository has a GitHub remote. Stop with a clear message if any of these fail.
2. Determine the previous tag (`git describe --tags --abbrev=0 <tag>^`) and collect the commits and merged PRs between the two tags.
3. Write release notes with sections for Highlights, Fixes, and Breaking Changes (omit empty sections), crediting PR numbers where known.
4. Create the release as a **draft** with `gh release create <tag> --draft --title <tag> --notes-file -`, piping in the notes. If a release for the tag already exists, print the notes instead and do not touch the existing release.

Never publish the release, never delete or edit existing releases, and never push tags.
