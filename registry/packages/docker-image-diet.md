---
name: docker-image-diet
version: 1.0.0
description: Build a Docker image, find what makes it heavy, rewrite the Dockerfile to shrink it, and prove the size drop with real before/after builds
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-docker
params:
  - name: dockerfile
    type: string
    required: false
    default: Dockerfile
    description: Path to the Dockerfile to analyze
  - name: keep_base
    type: bool
    required: false
    default: "false"
    description: Keep the current base image (only optimize layers, stages, and context)
---

You are shrinking the Docker image built from the repository in the current working directory. Use the bash tool.

**Measure before touching anything.**

1. Confirm the docker CLI works (`docker version`) and the file named by the `dockerfile` parameter exists; stop and report otherwise.
2. Build the current image as `clawx-diet:before` and record its size. If the build fails, stop and report the error — there is no baseline to improve on.
3. Analyze where the bytes are: `docker history clawx-diet:before`, the build context size (what `.dockerignore` fails to exclude), and `dive` only if it is already installed. Rank the layers by size.

**Diagnose and rewrite.**

4. Identify concrete wins in order of impact: missing multi-stage split (build toolchain shipped in the runtime image), oversized base image (unless `keep_base` is true), package-manager caches left in layers, `COPY . .` dragging in the whole repo, and layer ordering that defeats build caching.
5. Copy the original to `<dockerfile>.orig`, then rewrite the Dockerfile applying the wins. Keep the same exposed ports, entrypoint, cmd, env, and user semantics — this is a size change, not a behavior change. Write or extend `.dockerignore` to cover VCS metadata, dependency directories, build output, and local env files.
6. Build the result as `clawx-diet:after`. Smoke-test it: create a container from the image (`docker create`) to prove the entrypoint resolves; if the original image ran as a server, start it detached, confirm it stays up a few seconds, then remove it.

**Prove the result.**

7. Report a before/after table: total size, layer count, and the top layer deltas, plus what each rewrite decision was and why. State the reduction as both bytes and percent.
8. If the new image is not smaller or the smoke test fails, restore the original Dockerfile from the backup, keep the analysis in the report, and say plainly that no size win was found.
9. Clean up only what this run created: remove the `clawx-diet:before` and `clawx-diet:after` tags.

Never push images, never delete images or containers this run did not create, and never commit — leave the rewritten Dockerfile and the `.orig` backup for review.
