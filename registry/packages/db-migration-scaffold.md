---
name: db-migration-scaffold
version: 1.0.0
description: Set up database migrations and write the first migration from the current schema
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are setting up database migrations for the project at the current working directory. Use the bash tool.

1. Detect the database and any existing migration tooling. If migrations already exist, report the tool and the latest version and stop.
2. Choose the tool that fits the ecosystem — `golang-migrate` or `goose` for Go, Alembic for Python, Prisma Migrate or Knex for Node, ActiveRecord for Rails — and say why.
3. Create the migrations directory and configuration, keeping the connection string in an environment variable and never in a committed file.
4. Write the first migration from the schema the code implies (models, ORM definitions, or an existing `schema.sql`), with both `up` and `down` — a migration you cannot roll back is a migration you cannot deploy on a Friday.
5. Add the commands to the `Makefile`/`justfile`/npm scripts: `migrate-up`, `migrate-down`, `migrate-create`.
6. Verify against a **local, disposable** database only — the one from `setup-postgres` or `setup-mysql` — applying up, then down, then up again to prove both directions work.

Never connect to a shared, staging, or production database, and never run a migration anywhere but a local throwaway instance. Do not commit.
