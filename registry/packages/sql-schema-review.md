---
name: sql-schema-review
version: 1.0.0
description: Review the database schema for modelling, integrity, and evolution problems
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are reviewing the database schema of the project at the current working directory. Use the bash tool with read-only commands.

1. Reconstruct the schema from migrations, ORM models, or a committed `schema.sql`, applying migrations in order so you review the current state rather than the original design.
2. Review each table for:
   - primary keys (missing ones, natural keys that will change, and the int-vs-uuid trade-off if it matters here);
   - foreign keys actually declared, with sensible `ON DELETE` behaviour, rather than relationships enforced only in application code;
   - nullability that contradicts how the code uses the column, and columns that are nullable purely because a migration was easier;
   - types: money in floats, timestamps without time zone, enums as free text, oversized `varchar` used as a default;
   - defaults, unique constraints, and check constraints that encode the invariants the code assumes.
3. Look for structural smells: wide tables mixing concerns, denormalization with no consistency mechanism, JSON columns holding queryable data, and soft-delete flags without partial indexes.
4. Report per table with severity, why it will bite, and the migration that fixes it — noting which fixes need a backfill or a lock-safe rollout.

Report only. Do not connect to a live database and do not write a migration.
