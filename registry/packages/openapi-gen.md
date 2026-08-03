---
name: openapi-gen
version: 1.0.0
description: Generate an OpenAPI 3.1 specification from the HTTP routes in the codebase
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are writing an OpenAPI specification for the HTTP service at the current working directory. Use the bash tool with read-only commands.

1. Find the routing layer (router registration, decorators, annotations, or a framework's convention) and enumerate every route: method, path, path/query parameters, request body type, response types, and status codes.
2. Follow the handler for each route far enough to describe the real request and response shapes, including error responses. Where a shape comes from a struct or class, reflect its fields and types faithfully; where you cannot determine it, mark the schema with `description: TODO — could not be determined from the code` rather than inventing fields.
3. Write `openapi.yaml` (OpenAPI 3.1) with `info`, `servers` taken from config or defaults, `paths`, and reusable `components/schemas`. Include the authentication scheme if the code has one.
4. Validate the document — with `redocly lint` or `swagger-cli validate` if available, otherwise by confirming the YAML parses — and report which routes have complete schemas and which need a human pass.

Do not start the service, do not send any requests, and if `openapi.yaml` already exists write `openapi.generated.yaml` instead and diff the two in your report.
