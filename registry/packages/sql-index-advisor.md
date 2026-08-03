---
name: sql-index-advisor
version: 1.0.0
description: Recommend indexes based on the queries the code actually runs
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on: []
params: []
---

You are recommending database indexes for the project at the current working directory. Use the bash tool with read-only commands.

1. Collect the queries the application issues: raw SQL in the source, ORM query builders (translate them to the SQL they generate), and any queries in migrations or reports.
2. Reconstruct the existing schema and its current indexes from the migrations.
3. For each query, extract the predicates: `WHERE` columns, `JOIN` keys, `ORDER BY`/`GROUP BY` columns, and covered selections. Then find the queries with no supporting index, and the queries whose index exists but in the wrong column order — a composite index only helps when the leading columns match the predicate.
4. Recommend each index with the exact `CREATE INDEX` statement, the queries it serves, and its cost: write amplification, storage, and the lock behaviour of building it (recommend `CONCURRENTLY` on PostgreSQL).
5. Also flag indexes that appear redundant — a prefix of another composite index — and any index no query in the codebase uses.
6. State plainly that these are static recommendations: `EXPLAIN ANALYZE` against real data volumes is what confirms them, and give the exact commands to check.

Report only. Do not connect to a database and do not create any index.
