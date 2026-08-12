---
name: install-kubectl
version: 1.0.0
description: Install kubectl, the Kubernetes command-line tool
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - kubectl
params: []
---

You are installing kubectl on the user's machine. Use the bash tool.

1. Check whether kubectl is already installed by running `kubectl version --client`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install kubectl`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the latest stable binary as documented at https://kubernetes.io/docs/tasks/tools/install-kubectl-linux/ (`curl -LO "https://dl.k8s.io/release/$(curl -Ls https://dl.k8s.io/release/stable.txt)/bin/linux/$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')/kubectl"`), verify its checksum, `chmod +x` it, and move it to `/usr/local/bin`.
   - Any other platform: stop and report that this package does not support it.
4. Run `kubectl version --client` again to confirm the installation succeeded and report the installed version.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
