# Upgrade PostgreSQL 16 and recover

The Compose files run the PostgreSQL version in `deploy/compose/dependencies.yaml`. A server cannot
open the files of an earlier major version, so an upgrade copies the data into a new location with a
backup and a restore. No start does this for you.

The old location is never written to. It is your way back, so keep it until the new database has
proved itself.

| Command | Does |
| --- | --- |
| `make db-backup FROM=<old location> BACKUP=<new directory>` | Copies the files of the stopped PostgreSQL 16 server, starts a server on the copy without network and writes the backup |
| `make db-restore BACKUP=<directory> TO=<new location>` | Restores into an empty location of the pinned version, compares every table with the source and only then puts the database in place |

Both run on the host and need Docker, not Go. A location is a Docker volume or an absolute host path.
They read `DB_NAME` and `DB_USER` from the environment or `.env`. They need no password: the role
keeps its own, so `DB_PASSWORD` stays as it is.

## Where the data is

`POSTGRES_DATA` in `.env` sets the location that Compose mounts:

- Unset, it is the volume `postgres-data`, which Docker calls `<project>_postgres-data`. The project
  is the name of the directory unless you changed it, for example `grindstone_postgres-data`.
- An absolute host path, such as `/srv/grindstone/postgres`. A relative path would start in
  `deploy/compose/`.
- Another volume, which Compose must know. Declare it in `compose.override.yaml` beside
  `compose.yaml`, or Compose stops with `refers to undefined volume`:

  ```yaml
  volumes:
      my-postgres:
          external: true
  ```

The database survives when Compose replaces the container. `docker compose down --volumes` deletes
the default volume. With PostgreSQL 16 data at the location, the container exits and
`docker compose logs postgres` says `there appears to be PostgreSQL data in`. That start adds an empty
directory `18` beside the old files, which PostgreSQL 16 ignores.

### Find an unnamed volume

Earlier versions of `compose.yaml` gave the database no volume of its own, so Docker made one with a
random name. **Find it before any `docker volume prune` or `docker system prune --volumes`, which can
delete it.** If the old container still exists, this prints the name:

```sh
docker inspect -f '{{range .Mounts}}{{.Name}}{{end}}' "$(docker compose ps -aq postgres)"
```

After `docker compose up` or `down` replaced or removed that container, list every volume with
PostgreSQL 16 data. This reads two files in each volume and changes none:

```sh
for v in $(docker volume ls -q); do
    docker run --rm --network none --mount "type=volume,source=$v,target=/v,readonly" \
        --entrypoint sh postgres:16-alpine -c \
        '[ "$(cat /v/PG_VERSION 2>/dev/null)" = 16 ] && stat -c "'"$v"' last used %y" /v/global/pg_control'
done
```

The list includes databases of other projects. Choose by the time of last use. To be sure, back up a
candidate: `contents.txt` in the backup lists its tables and their numbers of rows.

## Upgrade

Try the steps on a copy first. This makes one of a stopped database:

```sh
docker volume create rehearsal
docker run --rm -v OLD_VOLUME:/from:ro -v rehearsal:/to postgres:16-alpine cp -a /from/. /to/
```

1. Stop the applications, so that nothing is saved after the backup, then the database:
   `docker compose stop app postgres`.
2. Back up: `make db-backup FROM=OLD_VOLUME BACKUP=$HOME/grindstone-backup`. The directory is
   readable by you only. It holds all accounts and the digest of the database password, so treat it
   as a secret.
3. Restore into a new location, for example the default volume:
   `make db-restore BACKUP=$HOME/grindstone-backup TO=grindstone_postgres-data`. If you already started
   the new version, that volume holds a new database and the command refuses it. Name another
   location, or delete the volume once you know it holds nothing you need.
4. Set `POSTGRES_DATA` to that location, unless it is the default volume, and start:
   `docker compose up -d --wait`. For a volume that `db-restore` created, Compose warns that it `was
   not created by Docker Compose`, which is harmless.
5. Verify: `docker compose exec app make db-status` lists every migration as `applied`. A new release
   can bring `pending` ones, which `docker compose exec app make db-migrate` applies. Then sign in with
   an existing account.
6. Keep the old location and the backup until you are satisfied.

The backup holds the database `DB_NAME`. It leaves out other databases on the server, which it names,
and other roles, so a restore stops when an object belongs to one.

## Recover

`db-backup` and `db-restore` print the reason when they fail and remove what they wrote. The old
location is unchanged, so either correct the cause and run the command again, or go back:

1. Stop the new database: `docker compose stop postgres`.
2. Check out the release that ran PostgreSQL 16 and start it on the old location. An unnamed volume
   needs an entry for `postgres` in `compose.override.yaml` of that release:

   ```yaml
   services:
       postgres:
           volumes: ["old:/var/lib/postgresql/data"]
   volumes:
       old:
           name: OLD_VOLUME
           external: true
   ```

What was saved in the new database after the upgrade is not in the old one.

| Message | Do |
| --- | --- |
| `a server uses this location or did not shut down` | Stop the PostgreSQL 16 server. After a crash, start it once and stop it, so that it finishes its recovery. |
| `is not empty: name a new location` | Use another location. If a restore was killed, its unfinished files are in `upgrading` there. PostgreSQL refuses to start beside them. Delete that volume or directory. |
| `the restored content differs from the source` | Do not use the backup. Make a new one from the old location. |

When a command was killed, `docker ps --filter name=grindstone-upgrade` shows a server it left. Remove
it with `docker rm --force --volumes NAME`. An interrupted backup also leaves a volume
`grindstone-upgrade-<number>-copy` and a directory with the suffix `.partial`.

## Rehearsal of 27 December 2026

On disposable installations with generated secrets, from `postgres:16-alpine` to
`postgres:18.7-alpine`. `go test -count=1 -v ./tests/upgrade` repeats every step of the first table.

| Step | Outcome |
| --- | --- |
| Migrated and seeded PostgreSQL 16, signed in as the administrator and registered a member | One verified administrator, one unverified member and one pending event for the verification mail |
| `make db-backup` with the server running | Refused, no backup written |
| Stopped the server, took a checksum of its volume and ran `make db-backup` | Succeeded, checksum unchanged |
| `make db-restore` from a copy of the backup with a dump cut to three quarters | `pg_restore` stopped with an error, target empty |
| `make db-restore` from a copy whose recorded content was altered | Restored, then rejected as different from the source. Target empty and source checksum unchanged |
| Recovery: started PostgreSQL 16 on the source again | Administrator signed in. Accounts and pending event identical |
| Started the new version on the PostgreSQL 16 volume | Container exited and named the old data. PostgreSQL 16 still served it afterwards |
| `make db-restore` from the good backup into the same target, a host directory | Succeeded, every migration applied. Administrator signed in with the original password. Identifiers, password digests and pending event identical |
| `make db-restore` into that location again | Refused, records unchanged |
| Removed the container, created another and started the server twice | Records identical, schema unchanged |
| `make db-restore` into the default volume, then replaced the container | Records identical |

These steps were done by hand, on a copy of an installation with 300,001 accounts:

| Step | Outcome |
| --- | --- |
| Backup, then restore | About 3 seconds each |
| Ended `db-restore` with `SIGTERM` | Exit status 143, no container or volume left |
| Killed `db-restore` with `SIGKILL` during the restore | Unfinished files stayed. PostgreSQL 18.7 refused to start and named them. `db-restore` refused the location |
| Deleted that location and restored again | Succeeded |
| Replaced a container with an unnamed volume by the current one | The old volume stayed, unused, and the loop above found it |
