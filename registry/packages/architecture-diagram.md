---
name: architecture-diagram
version: 1.0.0
description: Generate a Mermaid architecture diagram of the system from the codebase
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are drawing an architecture diagram of the project at the current working directory. Use the bash tool with read-only commands.

1. Map the components: entry points (`main.*`, `cmd/`, server bootstrap files), internal packages or modules and how they import each other, and external dependencies visible in config — databases, caches, queues, third-party APIs, object storage.
2. Read the deployment surface too: `Dockerfile`, compose files, Kubernetes manifests, and Terraform, since they show what actually runs and how traffic arrives.
3. Write `docs/architecture.md` containing a Mermaid `flowchart` with one node per component, subgraphs for process or deployment boundaries, and edges labelled with the protocol (HTTP, gRPC, SQL, Kafka). Keep it to at most ~25 nodes; collapse leaf detail rather than drawing everything.
4. Below the diagram, add a short table of each component, its source location, and its responsibility in one line.
5. Validate the Mermaid block parses (`mmdc` if available; otherwise check the syntax by eye and say the render was not verified) and report anything you inferred rather than confirmed.

Modify no source files. If `docs/architecture.md` already exists, write `docs/architecture.generated.md` instead and say so.
