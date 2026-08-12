---
name: gha-docker-publish
version: 1.0.0
description: Add a GitHub Actions workflow that builds and publishes a container image to GHCR
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - dockerize
  - install-git
params: []
---

You are adding a container image publishing workflow to the project at the current working directory. Use the bash tool.

1. Confirm a `Dockerfile` exists; if not, stop and report that the `dockerize` package should run first. If a publishing workflow already exists, report it and stop.
2. Determine the image name from the repository (`ghcr.io/<owner>/<repo>`, lowercased) using `git remote get-url origin`.
3. Write `.github/workflows/docker-publish.yml` triggered on `push` to the default branch and on tags matching `v*`, with a job that:
   - sets `permissions: { contents: read, packages: write }`;
   - checks out the code and sets up Buildx;
   - logs in to `ghcr.io` with `docker/login-action` using `${{ github.actor }}` and `${{ secrets.GITHUB_TOKEN }}` — never a hardcoded credential;
   - derives tags and labels with `docker/metadata-action` (branch, semver from the tag, and the commit SHA);
   - builds and pushes with `docker/build-push-action`, with GitHub Actions layer caching enabled, pushing only on `push` events and not on pull requests.
4. Pin each action to a released major version and note in the report that pinning to a commit SHA is stricter still.
5. Verify the image builds locally with `docker build .` if Docker is available; otherwise say the check was skipped.

Do not commit the workflow, do not push an image from this machine, and do not create or read any registry credentials.
