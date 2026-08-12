---
name: security-policy-gen
version: 1.0.0
description: Add a SECURITY.md describing supported versions and how to report vulnerabilities
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-git
params: []
---

You are writing `SECURITY.md` for the repository at the current working directory. Use the bash tool.

1. If `SECURITY.md` or `.github/SECURITY.md` already exists, print it and stop.
2. Gather what you can verify: released versions and their dates (`git tag --sort=-creatordate` and any CHANGELOG), the project's maintainers, and whether GitHub private vulnerability reporting or a security contact is mentioned anywhere.
3. Write `SECURITY.md` with:
   - a Supported Versions table based on the real release history;
   - reporting instructions that prefer GitHub's private vulnerability reporting, with a contact address as the fallback — leave `<security contact>` as a placeholder rather than inventing an address;
   - the response expectations (acknowledgement window, disclosure timeline) written as a proposal for the maintainer to adjust;
   - a short "please do not" list covering public issues for undisclosed vulnerabilities and testing against production systems.
4. Point out anything you had to guess, especially the contact address and the support window.

Do not invent a security contact, do not commit the file, and do not enable any GitHub setting.
