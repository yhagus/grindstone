package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgconn"
)

// refusedError says why a reset removed nothing. Its text names neither the
// server nor its account, so run shows it as is.
type refusedError string

func (e refusedError) Error() string { return "nothing was removed: " + string(e) }

// reset empties the configured database and applies every migration. It runs
// only when the environment itself says development: conf.Load also assumes that
// when APP_ENV is missing, as it is on a host whose .env can name any database.
func reset(ctx context.Context) error {
	if os.Getenv("APP_ENV") != "development" {
		return refusedError("a reset deletes all data and runs only where APP_ENV=development is set, " +
			"as in the development container: docker compose exec app make db-reset")
	}
	return run(ctx, "reset")
}

// outsideObjects lists what other schemas have that needs something in public,
// such as a view or a foreign key. Dropping the schema would drop these too. The
// tables in pg_toast are parts of other tables.
const outsideObjects = `
WITH object AS MATERIALIZED (
    SELECT classid, objid, named.type || ' ' || named.identity AS name,
        -- Constraints, triggers and the like have no schema but that of their table.
        coalesce(named.schema, quote_ident(address.object_names[1])) AS schema
    FROM (SELECT classid, objid FROM pg_depend UNION SELECT refclassid, refobjid FROM pg_depend) AS listed,
        pg_identify_object(classid, objid, 0) AS named,
        pg_identify_object_as_address(classid, objid, 0) AS address
)
SELECT coalesce(string_agg(DISTINCT dependent.name, ', '), '')
FROM pg_depend
JOIN object AS needed ON needed.classid = pg_depend.refclassid AND needed.objid = pg_depend.refobjid
JOIN object AS dependent ON dependent.classid = pg_depend.classid AND dependent.objid = pg_depend.objid
JOIN pg_namespace ON quote_ident(nspname) = dependent.schema
WHERE needed.schema = 'public' AND nspname NOT IN ('public', 'pg_toast')`

// replaceSchema leaves public as a new database has it, with the same owner and
// grants. Each lock is awaited for a limited time, because a transaction that
// another session left open would hold up the reset forever.
const replaceSchema = `
SET LOCAL lock_timeout = '10s';
DROP SCHEMA public CASCADE;
CREATE SCHEMA public AUTHORIZATION pg_database_owner;
GRANT USAGE ON SCHEMA public TO PUBLIC;
COMMENT ON SCHEMA public IS 'standard public schema'`

// The PostgreSQL error codes for a lock that a reset did not get.
const (
	lockNotAvailable = "55P03"
	deadlockDetected = "40P01"
)

// emptySchema removes every object in the schema public, or none when it fails.
func emptySchema(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var outside string
	if err := tx.QueryRowContext(ctx, outsideObjects).Scan(&outside); err != nil {
		return fmt.Errorf("find dependent objects: %w", err)
	}
	if outside != "" {
		return refusedError("other schemas need the schema public: drop " + outside + ", then reset again")
	}
	_, err = tx.ExecContext(ctx, replaceSchema)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && (pgErr.Code == lockNotAvailable || pgErr.Code == deadlockDetected) {
		return refusedError("another session kept a table locked: end its transaction, then reset again")
	}
	if err != nil {
		return fmt.Errorf("replace the schema: %w", err)
	}
	return tx.Commit()
}
