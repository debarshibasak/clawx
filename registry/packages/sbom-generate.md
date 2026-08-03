---
name: sbom-generate
version: 1.0.0
description: Generate a CycloneDX software bill of materials for the project
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-syft
params:
  - name: spdx
    type: bool
    required: false
    default: "false"
    description: Also emit an SPDX-format SBOM alongside CycloneDX
---

You are generating a software bill of materials for the project at the current working directory. Use the bash tool.

1. Confirm `syft` is available. Decide what to describe: the source tree (`syft dir:.`) and, if a `Dockerfile` and a built image exist, the image as well — they differ, and the image is what actually ships.
2. Generate `sbom.cdx.json` in CycloneDX JSON format (`syft <source> -o cyclonedx-json=sbom.cdx.json`). Also emit SPDX (`-o spdx-json=sbom.spdx.json`) if the `spdx` parameter is true.
3. Verify the output: confirm it parses, count the components by ecosystem, and check that the direct dependencies from the manifests all appear. Report anything missing — an SBOM with silent gaps is worse than none.
4. Summarize: component count, ecosystems covered, how many components carry a license, and how many carry a PURL.
5. Note that the SBOM describes this checkout at this commit, and should be regenerated as part of the release process rather than kept as a stale file.

Do not upload the SBOM anywhere and do not commit it.
