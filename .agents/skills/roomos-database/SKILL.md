---
name: roomos-database
description: Change or review RoomOS PostgreSQL entities, TypeORM queries, transactions, and schema migrations in apps/api/src/shared/database. Use when persistence or schema behavior changes, including invoice and payment consistency.
---

# RoomOS database

Read root `AGENTS.md`. Paths and commands below assume repository root.

For DBML design discussions or design handoffs, use [roomos-db-design](../roomos-db-design/SKILL.md). When implementing an agreed design, read the relevant decisions in [db.dbml](../../../apps/api/db.dbml) first; it describes the target, not the currently deployed schema. Keep implementation and database validation status distinct from design decisions.

## Source of truth

- Entities and export barrel: `apps/api/src/shared/database/entities/`.
- Shared connection options: `apps/api/src/shared/database/database.helper.ts` (`buildDatabaseOptions`).
- CLI: `apps/api/src/shared/database/data-source.ts`, which loads root `.env` without overriding existing environment variables.
- Runtime: `apps/api/src/shared/database/typeorm-config.service.ts`, using ConfigService and the same options helper.
- Migrations: `apps/api/src/shared/database/migrations/`; DB readiness: `apps/api/scripts/wait-for-db.ts`.
- Scripts: `apps/api/package.json`. Old `libs/api-data` paths in docs are obsolete. Root `db:seed` has no matching API script; do not present it as working.

## Schema and query changes

Keep `synchronize: false`. Use Data Mapper, explicit relations and parameterized queries. Entity properties are camelCase and existing SQL columns are snake_case; inspect mappings before writing raw SQL.

Use `integer` for money, `date`/string for dates and `timestamptz`/Date for instants. Preserve check constraints, indexes, unique constraints and foreign-key behavior when changing entities; TypeORM generation may not supply every domain CHECK. Export new entities from the entities barrel because options use `Object.values(entities)`.

Use the transaction's manager for all related writes. For concurrent payment, invoice issue or token changes, assess locking and database uniqueness explicitly. A preflight lookup outside a transaction is not a uniqueness guarantee. Keep ContractOccupant history and invoice line price snapshots intact.

## Migration workflow

Read nearby migrations and make entity changes plus a new timestamped migration. Do not rewrite migrations already applied in other environments. Inspect up/down, data conversion, constraint names, null/default backfill and rollback data loss.

If a suitable local database is available and generation is needed:

```text
pnpm --filter @roomos/api run migration:generate src/shared/database/migrations/DescribeChange
```

The filtered script runs inside `apps/api`; the positional path is required. Inspect the generated SQL before running it. An offline migration can be authored from existing patterns, but report that database execution was not validated.

Apply to the intended authorized database with `pnpm --filter @roomos/api run migration:run`. Validate on a disposable database where appropriate; only exercise `migration:revert` when rollback is in scope and its data impact is acceptable. Do not run `db:reset` or drop schema as routine validation. Resolve the target before any schema mutation; do not expose connection secrets.

Build API for compile verification. SQL correctness and migration reversibility require an actual PostgreSQL check; a successful TypeScript build alone does not establish them.
