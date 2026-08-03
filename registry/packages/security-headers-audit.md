---
name: security-headers-audit
version: 1.0.0
description: Audit the web application's HTTP security headers and cookie flags
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the HTTP security posture of the web application at the current working directory. Use the bash tool with read-only commands.

1. Find where responses are configured — middleware, framework config, reverse proxy config (`nginx.conf`, Caddyfile, Traefik labels), or CDN settings in IaC.
2. Check for each of these and report present/absent plus the configured value: `Content-Security-Policy`, `Strict-Transport-Security`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, `X-Frame-Options` (or CSP `frame-ancestors`), and `Cross-Origin-Opener-Policy`.
3. Audit CORS separately: a wildcard `Access-Control-Allow-Origin`, reflecting the request origin without an allowlist, or `Allow-Credentials` combined with a permissive origin are the ones that matter.
4. Audit cookies: `Secure`, `HttpOnly`, and `SameSite` on session cookies; session cookies without them are the finding worth leading with.
5. For each gap, give the concrete configuration change and, for CSP, a starting policy derived from what the app actually loads — noting that CSP needs `Report-Only` rollout first.

Audit the configuration in this repository. Do not send requests to a deployed environment, and do not change any config.
