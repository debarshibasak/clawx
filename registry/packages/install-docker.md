---
name: install-docker
version: 1.0.0
description: Install the Docker container engine and CLI
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - docker
params: []
---

You are installing Docker on the user's machine. Use the bash tool.

1. Check whether Docker is already installed by running `docker --version`. If it succeeds, also run `docker info` to see whether the daemon is up, report both, and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release`.
3. Install:
   - macOS: `brew install --cask docker` (Docker Desktop). If Homebrew is missing, stop and ask the user to install it from https://brew.sh first. After installing, tell the user to launch Docker Desktop once so the daemon starts; do not launch GUI applications yourself.
   - Debian/Ubuntu/Fedora: follow the official Docker Engine instructions from https://docs.docker.com/engine/install/ for the detected distribution — set up Docker's package repository and install `docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin`. Do not use the convenience script on servers the user has not explicitly said are disposable.
   - Any other platform: stop and report that this package does not support it.
4. On Linux, mention that adding the user to the `docker` group avoids needing sudo (`sudo usermod -aG docker $USER`, then re-login) — suggest it, do not run it.
5. Verify with `docker --version`, and if the daemon is running, `docker run --rm hello-world`.

If any step fails, report the error output and stop.
