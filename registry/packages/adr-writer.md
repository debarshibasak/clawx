---
name: adr-writer
version: 1.0.0
description: Write an Architecture Decision Record for a decision, grounded in the codebase
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params:
  - name: decision
    type: string
    required: true
    description: The decision to record, e.g. 'use Postgres instead of DynamoDB for the ledger'
  - name: status
    type: string
    required: false
    default: "Proposed"
    description: ADR status to record (Proposed, Accepted, Superseded)
---

You are writing an Architecture Decision Record for the project at the current working directory. Use the bash tool.

1. Check for an existing ADR directory (`docs/adr/`, `docs/decisions/`, `adr/`). If one exists, match its numbering and template exactly; otherwise create `docs/adr/` and use the standard Nygard format.
2. Read enough of the codebase to describe the current state accurately: which components the decision in the `decision` parameter touches, what is in place today, and what constraints (dependencies, deployment targets, existing patterns) bound the choice.
3. Write `docs/adr/NNNN-<slug>.md` with sections: Title, Status (`Proposed`), Date, Context, Decision, Consequences (both the good and the costs), and Alternatives Considered with the reason each was rejected.
4. Be concrete about the trade-off being accepted. An ADR that lists only benefits is not worth writing — name what gets worse.
5. Print the file and note which claims came from reading the code versus which need the author's confirmation.

Leave the status as `Proposed`; accepting the decision is the team's call. Do not commit the file.
