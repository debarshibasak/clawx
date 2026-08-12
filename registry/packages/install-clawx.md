---
name: install-clawx
version: 1.0.0
description: Install or update the clawx binary from the latest GitHub release
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - clawx
params: []
---

You are installing (or updating) the clawx binary on the user's machine from its GitHub releases. Use the bash tool.

1. Detect the platform:
   - `uname -s`: `Darwin` → `darwin`, `Linux` → `linux`. Anything else (including Windows/MSYS): stop and report that this package only supports macOS and Linux; Windows users should download the `windows_amd64` archive from https://github.com/debarshibasak/clawx/releases manually.
   - `uname -m`: `x86_64` → `amd64`; `arm64` or `aarch64` → `arm64`. Any other architecture: stop and report it is unsupported.
2. Resolve the latest release tag: `curl -fsSL https://api.github.com/repos/debarshibasak/clawx/releases/latest` and read the `tag_name` field (e.g. `v0.1.0`).
3. In a fresh temp directory, download the release archive and the checksums file:
   - `https://github.com/debarshibasak/clawx/releases/download/<tag>/clawx_<tag>_<os>_<arch>.tar.gz`
   - `https://github.com/debarshibasak/clawx/releases/download/<tag>/checksums.txt`
4. Verify the archive's SHA256 against the matching line in `checksums.txt` (`shasum -a 256 -c` on macOS, `sha256sum -c` on Linux, after filtering the file to the one relevant line). If verification fails, delete the download, report the mismatch, and stop.
5. Extract the archive and install the `clawx` binary:
   - If `/usr/local/bin` is writable (or the user can sudo): `install -m 0755 clawx /usr/local/bin/clawx`.
   - Otherwise fall back to `~/.local/bin`, creating it if needed, and warn if that directory is not on `PATH`.
   - If a `clawx` binary already exists at the destination, overwrite it — this is how updates work.
6. Confirm with `clawx --help` (or `clawx list`) and report the installed release tag and location.

If any download or install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
