#!/bin/sh
# Moves the database of a stopped PostgreSQL 16 server into a new, empty
# location of the version that deploy/compose/dependencies.yaml pins. It needs
# only Docker and never writes to the old location.
#
# Usage: postgres-upgrade.sh backup FROM BACKUP
#        postgres-upgrade.sh restore BACKUP TO
#
# FROM and TO are a Docker volume or an absolute host path. BACKUP is a
# directory on the host that backup creates. DB_NAME and DB_USER come from the
# environment or .env. The password moves with the database, unread.
set -eu

old_image=postgres:16-alpine
new_image=$(sed -n 's/^ *image: \(postgres:.*\)$/\1/p' deploy/compose/dependencies.yaml)
# Where a restore works until it succeeded. The image refuses to start beside
# a database at */docker, so an interrupted restore cannot pass for a finished
# or an empty one.
unfinished=/var/lib/postgresql/upgrading

run=grindstone-upgrade-$$
server=       # the running container
copy=         # the volume with the copy of the old files
backup_part=  # the backup being written
restoring=    # the --mount source of a location that holds an unfinished restore
new_volume=   # the target volume, if this run created it

fail() {
    echo "postgres-upgrade: $*" >&2
    exit 1
}

cleanup() {
    status=$?
    trap - EXIT
    [ -z "$server" ] || docker rm --force --volumes "$server" >/dev/null || true
    [ -z "$copy" ] || docker volume rm "$copy" >/dev/null || true
    [ -z "$backup_part" ] || rm -rf "$backup_part"
    [ -z "$restoring" ] || docker run --rm --mount "$restoring,target=/var/lib/postgresql" \
        --entrypoint rm "$new_image" -rf "$unfinished" || true
    [ -z "$new_volume" ] || docker volume rm "$new_volume" >/dev/null || true
    exit "$status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# setting prints a database setting from the environment, .env or its default.
setting() {
    value=$(printenv "$1") || value=
    if [ -z "$value" ] && [ -f .env ]; then
        value=$(sed -n "s/^$1=//p" .env | tail -n 1 | sed "s/^\([\"']\)\(.*\)\1\$/\2/")
    fi
    printf '%s\n' "${value:-starter}"
}

# mount_of prints the --mount type and source of a location.
mount_of() {
    case $1 in
        /*) echo "type=bind,source=$1" ;;
        */* | .*) fail "$1 is a relative path: use an absolute path or the name of a volume" ;;
        *) echo "type=volume,source=$1" ;;
    esac
}

# volume_exists tells whether docker knows the volume. Mounting an unknown one
# would create it.
volume_exists() {
    docker volume inspect "$1" >/dev/null 2>&1
}

# await waits until the server accepts connections. While the image creates a
# database, its server listens on a socket only, so ask over TCP.
await() {
    tries=0
    until docker exec "$server" pg_isready --quiet --host 127.0.0.1; do
        tries=$((tries + 1))
        if [ "$tries" -ge 120 ] || [ "$(docker inspect --format '{{.State.Running}}' "$server")" != true ]; then
            docker logs --tail 20 "$server" >&2
            fail "PostgreSQL did not start"
        fi
        sleep 1
    done
}

# sql runs the statements on standard input and prints bare rows.
sql() {
    docker exec --interactive "$server" psql --no-psqlrc --no-password --quiet --tuples-only --no-align \
        --set ON_ERROR_STOP=1 --username "$user" --dbname "$database"
}

# contents prints every table with its number of rows and a checksum of them
# that ignores their order, then the position of every sequence.
contents() {
    sql <<'SQL'
SET timezone = 'UTC';
SET datestyle = 'ISO';
SET intervalstyle = 'postgres';
SET extra_float_digits = 3;
SELECT format('SELECT %L, count(*), coalesce(sum(hashtextextended(whole_row::text, 0)::numeric), 0) FROM %I.%I AS whole_row',
              nspname || '.' || relname, nspname, relname)
FROM pg_class JOIN pg_namespace ON pg_namespace.oid = relnamespace
WHERE relkind = 'r' AND nspname <> 'information_schema' AND nspname NOT LIKE 'pg\_%'
ORDER BY nspname COLLATE "C", relname COLLATE "C"
\gexec
SELECT schemaname || '.' || sequencename, last_value FROM pg_sequences
ORDER BY schemaname COLLATE "C", sequencename COLLATE "C";
SQL
}

backup() {
    from=$(mount_of "$1")
    case $1 in
        /*) [ -d "$1" ] || fail "no directory $1" ;;
        *) volume_exists "$1" || fail "no volume $1" ;;
    esac
    [ ! -e "$2" ] || fail "$2 exists: name a new directory for the backup"

    # Even a server that only reads writes to its files, so it gets a copy.
    docker volume create "$run-copy" >/dev/null
    copy=$run-copy
    docker run --rm --mount "$from,target=/from,readonly" --mount "type=volume,source=$copy,target=/copy" \
        --entrypoint sh "$old_image" -c '
        if [ "$(cat /from/PG_VERSION 2>/dev/null)" != 16 ]; then
            echo "no PostgreSQL 16 data: name the location that holds PG_VERSION" >&2
            exit 1
        fi
        if [ -e /from/postmaster.pid ]; then
            echo "a server uses this location or did not shut down: stop it, or start and stop it again" >&2
            exit 1
        fi
        cp -a /from/. /copy/' || fail "cannot back up $1"

    umask 077
    mkdir "$2.partial" || fail "cannot create $2.partial: remove it if an interrupted backup left it"
    backup_part=$2.partial
    server=$(docker run --detach --name "$run" --network none \
        --mount "type=volume,source=$copy,target=/var/lib/postgresql/data" \
        "$old_image" postgres -c listen_addresses=127.0.0.1)
    await
    docker exec "$server" pg_dump --no-password --format custom --username "$user" --dbname "$database" \
        >"$backup_part/database.dump"
    contents >"$backup_part/contents.txt"
    # The stored digest, so that DB_PASSWORD stays valid without being read.
    sql >"$backup_part/password.sql" <<'SQL'
SELECT format('ALTER ROLE %I PASSWORD %L;', rolname, rolpassword) FROM pg_authid WHERE rolname = current_user;
SQL
    others=$(sql <<'SQL'
SELECT string_agg(datname, ', ') FROM pg_database
WHERE NOT datistemplate AND datname NOT IN ('postgres', current_database());
SQL
    )
    mv "$backup_part" "$2"
    backup_part=
    [ -z "$others" ] || echo "Not in the backup, because DB_NAME names another database: $others"
    echo "Backed up database $database to $2. $1 is unchanged."
}

restore() {
    for file in database.dump contents.txt password.sql; do
        [ -s "$1/$file" ] || fail "$1 is no finished backup: it has no $file"
    done
    to=$(mount_of "$2")
    case $2 in
        /*) mkdir -p "$2" ;;
        *) volume_exists "$2" || { docker volume create "$2" >/dev/null && new_volume=$2; } ;;
    esac
    # Not at the path of the image, whose content Docker copies into an empty volume.
    docker run --rm --mount "$to,target=/to" --entrypoint sh "$new_image" -c '[ -z "$(ls -A /to)" ]' ||
        fail "$2 is not empty: name a new location"

    # Only for the new server to start with; password.sql replaces it. Docker
    # reads it from the environment, so it is in no argument.
    POSTGRES_PASSWORD=$(od -An -N32 -tx1 /dev/urandom | tr -d ' \n')
    export POSTGRES_PASSWORD
    restoring=$to
    server=$(docker run --detach --name "$run" --network none --mount "$to,target=/var/lib/postgresql" \
        --env PGDATA="$unfinished/docker" --env POSTGRES_PASSWORD \
        --env POSTGRES_USER="$user" --env POSTGRES_DB="$database" "$new_image")
    await
    docker exec --interactive "$server" pg_restore --no-password --exit-on-error --single-transaction \
        --username "$user" --dbname "$database" <"$1/database.dump" || fail "restore failed: $2 stays empty"
    sql <"$1/password.sql"
    contents | cmp -s - "$1/contents.txt" || fail "the restored content differs from the source: $2 stays empty"
    echo 'ANALYZE;' | sql

    docker stop --timeout 60 "$server" >/dev/null
    docker rm --volumes "$server" >/dev/null
    server=
    # PGDATA is the place where the image looks for its database.
    docker run --rm --mount "$to,target=/var/lib/postgresql" --env UNFINISHED="$unfinished" \
        --entrypoint sh "$new_image" -c '
        mkdir -p "${PGDATA%/*}" && sync && mv "$UNFINISHED/docker" "$PGDATA" && rmdir "$UNFINISHED"'
    restoring=
    new_volume=
    echo "Restored database $database to $2 and compared every table with the source."
}

[ -n "$new_image" ] || fail "deploy/compose/dependencies.yaml pins no postgres image"
if [ $# -ne 3 ] || [ -z "$2" ] || [ -z "$3" ]; then
    fail "usage: make db-backup FROM=<volume or path> BACKUP=<directory>
       make db-restore BACKUP=<directory> TO=<volume or path>"
fi
user=$(setting DB_USER)
database=$(setting DB_NAME)
case $1 in
    backup) backup "$2" "$3" ;;
    restore) restore "$2" "$3" ;;
    *) fail "unknown command $1" ;;
esac
