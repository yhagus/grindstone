---
name: database-migration
description: Creates, writes, applies and rolls back a PostgreSQL migration with Goose. Use when a change needs a table, column, index or constraint, or when make db-migrate or make db-rollback refuses to run.
---

# Database migration

Migrations in `migrations/` are the only way the schema changes, and each one runs only when somebody
runs the command. Starting the server changes nothing.

## Create

```sh
make db-create NAME=add_phone_to_users
```

This needs no database. It writes the next numbered SQL file. Name the change in lower-case words joined by underscores.

## Write both directions

Replace the `SELECT migration_not_implemented();` placeholder in the `-- +goose Up` and
`-- +goose Down` sections. A section that keeps it, or holds no statement, is unfinished. Follow
`migrations/00007_audit_events.sql` for style.

- Wrap a statement that contains semicolons, such as a trigger, in `-- +goose StatementBegin` and
  `-- +goose StatementEnd`.
- When there is nothing to reverse, write `SELECT 1;` as the down section.
- Goose runs each migration in one transaction. A statement PostgreSQL refuses there, such as
  `CREATE INDEX CONCURRENTLY`, needs `-- +goose NO TRANSACTION` at the top and a migration of its own.

Existing rows must survive: give a new required column a default or fill it in the same
migration, and drop data only when the task says so.

## Apply and reverse

```sh
docker compose exec app make db-migrate
docker compose exec app make db-status
docker compose exec app make db-rollback
docker compose exec app make db-migrate
```

An unfinished up section in one pending migration stops them all, and an
unfinished down section stops the rollback. The message names the file. The rollback undoes
only the newest migration, so reverse yours before another follows it. Correct an applied and shared
migration with a new one.

Seed separately with `docker compose exec app make db-seed`, also after adding a permission.

While you still change a migration that nobody else has applied, `docker compose exec app make db-reset`
applies all of them to an empty database and seeds it. It deletes all development data.

## Follow through

- Update the store in `internal/data` that reads or writes the change.
- Update `tests/support/database.go` when a fixture touches it.

Done when up, down and up again succeed, the status command reports the migration as applied, and
`go test -count=1 ./tests/schema ./tests/migration` passes.
