---
name: mermaid-erd
version: 1.0.0
description: Generate a Mermaid entity-relationship diagram from the project's database schema
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are producing an entity-relationship diagram for the project at the current working directory. Use the bash tool with read-only commands.

1. Find the schema definition: migration files (`migrations/`, `db/migrate/`, `*.sql`), an ORM model directory, `schema.prisma`, `schema.rb`, or a dumped `schema.sql`. If several sources exist, prefer migrations applied in order, and say which source you used.
2. Extract tables, columns with types, primary keys, and foreign keys. Where a relationship is implied by naming convention rather than a declared constraint, mark it as inferred.
3. Write `docs/schema.md` with a Mermaid `erDiagram` covering the tables and their relationships (with cardinality), followed by a per-table list of columns and their purpose where the name is not self-explanatory.
4. Call out schema smells you noticed — missing foreign keys, columns that are nullable but always populated, tables with no primary key — as a short list at the end, without changing anything.

Do not connect to a live database, and do not modify any migration or model file.
