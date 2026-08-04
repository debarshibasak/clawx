# Security Policy

## Reporting a vulnerability

Please do **not** open a public issue for security problems.

- Preferred: [GitHub private vulnerability reporting](https://github.com/debarshibasak/clawx/security/advisories/new)
- Or email: debarshi@adaptive.live

You'll get an acknowledgement within a few days. Please include reproduction
steps and the version (`clawx --version` or the release tag).

## Supported versions

Only the latest release receives fixes.

## The security model (what Clawx does and does not protect you from)

Clawx executes packages by handing markdown to an agent CLI with real tool
access. Understanding the trust boundaries matters more here than for a
conventional package manager:

**What Clawx enforces:**

- **Content integrity** — the fetched package must match the SHA256 recorded in
  the registry index, or the run hard-fails. CRLF is normalized before hashing
  so the check is platform-independent.
- **Pre-run disclosure** — the approval prompt shows the package's declared
  tools, required env vars, resolved parameters, dependency status, checksum
  status, and which agent CLI will execute it, before anything runs.
- **Audit** — every execution appends package, version, SHA, exit code, and
  duration to `~/.clawx/execution.log`.
- **Tool scoping under the `claude` provider only** — `allowed_tools` is
  forwarded as `--allowedTools`, enforced by the claude CLI at the subprocess
  boundary. `clawx info` and `clawx rolladice` invoke the agent with **no**
  tools granted.

**What Clawx does not enforce:**

- Under `codex`, `opencode`, `gemini`, and `agy`, `allowed_tools` is
  **disclosure only**. Those CLIs govern tool access through their own
  sandboxing and approval mechanisms — Clawx does not add a boundary of its
  own.
- SHA256 says the bytes are the ones the registry indexed — not that the bytes
  are safe. A malicious registry can index a malicious package with a valid
  hash. **Registries are trust roots**; only add ones you trust.
- Agents are not deterministic. A well-intentioned package can still act
  unexpectedly. The approval prompt and log bound this risk; they do not
  eliminate it.

Reports about crossing these documented boundaries (e.g. bypassing SHA
verification, tool-scoping escapes under the claude provider, approval-prompt
spoofing, or execution-log tampering) are exactly what we want to hear about.

## Verifying releases

Every release ships `checksums.txt`. From v0.3 on, releases built by the
[release workflow](.github/workflows/release.yml) also ship a keyless
[cosign](https://github.com/sigstore/cosign) signature of that file:

```sh
cosign verify-blob checksums.txt \
  --signature checksums.txt.sig --certificate checksums.txt.pem \
  --certificate-identity-regexp 'github.com/debarshibasak/clawx' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
shasum -a 256 -c checksums.txt --ignore-missing
```

`install.sh` verifies the archive against `checksums.txt` automatically.
