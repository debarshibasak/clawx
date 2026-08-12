---
name: install-supabase-cli
version: 1.0.0
description: Install the Supabase command-line interface
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
provides:
  - supabase
params: []
---

You are installing the Supabase CLI on the user's machine. Use the bash tool.

1. Check whether it is already installed by running `supabase --version`. If that succeeds, report the installed version and stop.
2. Detect the platform with `uname -s`; on Linux also read `/etc/os-release` to identify the distribution.
3. Install:
   - macOS: `brew install supabase/tap/supabase`. If Homebrew itself is missing, stop and ask the user to install it from https://brew.sh first.
   - Linux: download the `.deb`/`.rpm` package or the `supabase_linux_<arch>.tar.gz` archive from https://github.com/supabase/cli/releases/latest and install it.
   - Any other platform: stop and report that this package does not support it.
4. Run `supabase --version` again to confirm the installation succeeded and report the installed version.

Do not run `supabase init`, `supabase start`, or `supabase login`.

If an install command fails, report the error output and stop rather than trying unrelated install methods. Do not modify shell profiles or dotfiles.
