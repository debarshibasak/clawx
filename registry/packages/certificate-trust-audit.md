---
name: certificate-trust-audit
version: 1.0.0
description: Audit the trusted root certificates and trust setting overrides on this device
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are auditing the certificate trust configuration of the machine you are running on, for its administrator. Use the bash tool with read-only commands.

1. Detect the platform with `uname -s`.
2. On macOS enumerate: the System keychain roots (`security find-certificate -a -p /Library/Keychains/System.keychain`), the login keychain's certificates, admin trust settings (`sudo security dump-trust-settings -d`) and user trust settings (`security dump-trust-settings`), and any certificate payloads delivered by a configuration profile.
3. On Linux enumerate: `/usr/local/share/ca-certificates`, `/etc/pki/ca-trust/source/anchors`, and the compiled bundle, plus `trust list` where p11-kit is present.
4. For each non-Apple/non-distribution root, report subject, issuer, validity dates, key size and signature algorithm, and how it got there — MDM profile, manual install, or bundled with an application.
5. Flag what matters: a root installed manually rather than by the OS or MDM, roots associated with TLS-intercepting proxies or debugging tools (mitmproxy, Charles, Fiddler, or a corporate inspection appliance), expired or soon-to-expire roots, weak algorithms (SHA-1, RSA-1024), and any explicit trust override that marks a certificate as always-trusted. State plainly what a trusted root means: its holder can transparently intercept TLS traffic from this device.

Read-only: add, remove, or change trust for nothing, and never export a private key or its material. Report the certificate's identity, not its contents.
