# Install, upgrade and recover a deployment

A deployment runs on one host with Docker. Choose who runs its dependencies:

| `DEPLOY_DEPENDENCIES` | Containers | Files |
| --- | --- | --- |
| `local` (default) | six: `web`, `api`, `queue`, `postgres`, `redis`, `rustfs` | `compose.deploy.yaml`, `compose.deploy.local.yaml` in `deploy/compose/` |
| `external` | three: `web`, `api`, `queue` | `compose.deploy.yaml` in `deploy/compose/` |

`api` and `queue` run the same image with another argument. Only `web` publishes a port, and `rustfs`
one for the files that browsers transfer. No other container belongs to a running deployment: the
commands below remove theirs when they end.

| Command | Does |
| --- | --- |
| `make setup` | Creates `.env` or fills its missing secrets, and checks it |
| `make up` | Starts the deployment and waits until it is healthy. Builds an image only when there is none |
| `make down` | Removes the containers and keeps the data |
| `make deploy-db-migrate`, `make deploy-db-status` | Applies the migrations of the image, or lists them |
| `make deploy-db-seed` | Creates the administrator, and the starting roles, status categories, work item types, priorities and kinds of relationships of workspaces that never received them. Keeps passwords and what was customized when repeated |
| `make deploy-storage-init` | Creates the private bucket or corrects its settings |
| `make deploy-storage-status` | Shows whether the API reaches the storage and what the files take. Fails unless the storage is ready |
| `make deploy-queue-status` | Shows whether the queue runs and what waits for it |
| `sh scripts/deploy.sh …` | Any other Docker Compose command on the deployment, such as `ps` or `logs -f api` |

These commands act on the deployment only. Its Compose project is `grindstone-deploy`, apart from the
development environment in the same directory. `make db-migrate`, `make db-seed` and
`docker compose …` belong to development, which is why those of a deployment have the prefix `deploy-`.

A start never migrates or seeds.

## Prerequisites and release identity

Use a clean checkout of the release on a host with a POSIX shell, Make, Docker Engine and the
Compose plugin with health checks, `start_interval` and `up --wait`. Allow downloads for setup
and builds. Reserve ports 8000 and 9000 on loopback, persistent storage for all three services
and separate space for recovery. Protect the checkout and its generated `.env` from other users.
For other computers arrange DNS, HTTPS and a trusted proxy. SMTP and monitoring are optional.

The supported local stack is PostgreSQL 18.7, Redis 8.2.13 and RustFS 1.0.7 as pinned in
`deploy/compose/dependencies.yaml`. Use matching versions for supplied services. This checkout
targets schema 65. Start from an empty installation or follow the upgrade procedure for the
rehearsed schema 64 source. Stop on an unknown version or unexpected migration history.
A restore requires the original application and schema before any further upgrade.

### Prepare and check a candidate

Release engineers need Git, Python 3.9 or later, Go and the [development tools](development.md)
including Chromium. From a clean commit, keep the manifest outside the checkout.

```sh
make ci
sh scripts/candidate.sh 1.0.0-rc.2 "$PWD/../candidate.json"
GRINDSTONE_CANDIDATE="$PWD/../candidate.json" go test -count=1 -v -run '^TestDeployment$' ./tests/deployment
```

The script builds `make image` and `make web-image` from one Git archive and refuses to replace
an existing tag or manifest. It checks both images' version and revision labels and scans the
saved configuration and each layer for environment files, private key headers and Grindstone
secret assignments. Review build inputs separately because the scan cannot recognize arbitrary
credentials. Keep the JSON with the evidence. Each digest is a local Docker image ID, independent
of the tag. Unpublished images can lack a registry digest. The rehearsal checks both tags,
compares running image IDs including the queue and reads the version from System Health.
For final evidence compare `git rev-parse HEAD` with the manifest revision as well.

For installation, load the verified images on the operator host. Export `IMAGE` and `WEB_IMAGE`
using the recorded backend and web tags and keep them in the deployment environment across
commands. Before starting, compare these two IDs with the trusted manifest and stop on any
difference or missing image. After starting, compare the first two running IDs with the backend
and the third with the web image.

```sh
docker image inspect --format '{{.Id}}' "$IMAGE" "$WEB_IMAGE"
# After make up
for service in api queue web; do
    docker inspect --format '{{.Image}}' "$(sh scripts/deploy.sh ps -q "$service")"
done
```

The release owner records a go or hold after reviewing evidence and open risks. A critical
failure requires a hold. Publication is a separate action.

## Install with local dependencies

In a clean checkout:

```sh
make setup
make up
make deploy-db-migrate
make deploy-db-seed
make deploy-storage-init
```

Until the migration, the queue logs `outbox dispatch failed`. Registration is refused until
the seed and by invitation only after it, until an administrator
[chooses another mode](api.md#admission).

Open http://localhost:8000 and sign in as `SEED_ADMIN_EMAIL` with `SEED_ADMIN_PASSWORD`, both in `.env`.
Browsers keep the session over plain HTTP on `localhost` only, and Safari may not even there: see
[One address or two hosts](operations.md#one-address-or-two-hosts).

`sh scripts/deploy.sh ps --all` lists the six containers, each `healthy`.

The addresses `DB_ADDR`, `REDIS_ADDR` and `STORAGE_ENDPOINT` in `.env` do not matter here, because the
Compose file sets those of the containers. It also allows the unencrypted connection to its own
database, which stays inside the network of the project.

These settings in `.env` change what the host publishes. The addresses that browsers use follow the
ports unless you set them.

| Setting | Default | Purpose |
| --- | --- | --- |
| `WEB_PORT` | `8000` | Port of the application |
| `STORAGE_PORT` | `9000` | Port for file transfers |
| `PUBLISH_ADDRESS` | `127.0.0.1` | Address of the host that both ports listen on |
| `DEPLOY_PROJECT` | `grindstone-deploy` | Name of the Compose project, for a second deployment on the host |
| `IMAGE`, `WEB_IMAGE` | `grindstone:latest`, `grindstone-web:latest` | Images to run |

To serve other computers, put a proxy with HTTPS on the host in front of both ports. Set `WEB_APP_URL`
and `STORAGE_PUBLIC_ENDPOINT` to its addresses, then run `make up` and `make deploy-storage-init`. For a
host each for the application and the API, send both to `WEB_PORT` and set `CORS_ORIGINS` and
`NUXT_PUBLIC_API_BASE_URL` too. Then [name the proxy](#behind-your-own-proxy).

`make setup` starts with `MAIL_MODE=local`, which sends no mail and lets no visitor register. An
administrator [invites](api.md#invitations) new users privately instead. To use a mail server, see
[Send mail](#send-mail).

## Install with your own dependencies

1. Run `make setup`, then set these in `.env`:

   ```sh
   DEPLOY_DEPENDENCIES=external
   DB_ADDR=db.example.com:5432
   DB_NAME=grindstone
   DB_USER=grindstone
   DB_PASSWORD=...
   DB_SSLMODE=verify-full
   REDIS_ADDR=redis.example.com:6379
   REDIS_PASSWORD=...
   STORAGE_ENDPOINT=https://s3.example.com
   STORAGE_PUBLIC_ENDPOINT=https://s3.example.com
   STORAGE_BUCKET=grindstone
   STORAGE_ACCESS_KEY=...
   STORAGE_SECRET_KEY=...
   ```

2. Check them: `make setup APP_ENV=production`.
3. Continue with `make up` and the three commands after it, as above.

The database must accept encrypted connections: the server refuses `DB_SSLMODE=disable`. `verify-full`
needs a certificate from a public authority, because the image has no place for your own. `require`
encrypts without checking the certificate. Redis is reached without encryption, so keep it on
a private network even with a password, and see [what it needs](operations.md#redis-and-queued-work). For a service on the
same host, use the name `host.docker.internal`.

To change the shape later, run `make down` first and move the data yourself.

## Behind your own proxy

Without further settings every visitor behind a proxy has the address of that proxy. They share one
throttle limit, so ten sign-ins in a minute lock everyone out, and the audit records name the proxy.
Set `TRUSTED_PROXIES` in `.env` to the address that the `web` container sees for the proxy, then run
`make up`:

```sh
TRUSTED_PROXIES=172.20.0.1
```

It takes IP addresses and CIDR ranges, separated by commas without spaces. The proxy must append the
address of its client to `X-Forwarded-For`, or replace the header with it, and set
`X-Forwarded-Proto`. From any other address both headers are ignored.

A proxy on the same host does not arrive as `127.0.0.1`:

- With Docker Engine on Linux it has the gateway address of the project's network, which this prints
  while the deployment runs:

  ```sh
  docker network inspect --format '{{range .IPAM.Config}}{{.Gateway}} {{end}}' grindstone-deploy_default
  ```

- Docker Desktop passes connections through its virtual machine. Depending on the version they
  arrive from that gateway too, or from an address of the machine such as `192.168.65.1`.

To see the address on any system, leave `TRUSTED_PROXIES` empty, sign in through the proxy and read
the `ip` of the newest record:

```sh
sh scripts/deploy.sh logs --no-log-prefix api | grep '"msg":"audit"' | tail -n 1
```

`make down` removes the network, and the next one can have another gateway. Look again after it, or
name a range that covers Docker's networks, such as `172.16.0.0/12`, if no visitor has an address in it.

Keep `PUBLISH_ADDRESS` at `127.0.0.1`. Whoever reaches the port without the proxy can arrive from the
same gateway, and could then claim any address.

## Send mail

With either kind of dependencies, set these in `.env`, `SEED_ADMIN_EMAIL` before the first seed:

```sh
MAIL_MODE=smtp
SMTP_ADDR=smtp.example.com:587
MAIL_FROM=Grindstone <no-reply@example.com>
WEB_APP_URL=https://grindstone.example.com
STORAGE_PUBLIC_ENDPOINT=https://files.example.com
SEED_ADMIN_EMAIL=you@example.com
```

Check them with `make setup APP_ENV=production`, then run `make up` and `make deploy-storage-init`.

Users who joined by invitation have not verified their address, so their next sign-in needs the link that
`POST /api/v1/auth/email/resend` mails them. New invitations stop working.

Visitors still cannot register: an administrator [opens registration](api.md#admission) to everyone or
to approved email domains.

A mailed link opens on any computer, so the application needs an address that others reach. Its pages
load files from `STORAGE_PUBLIC_ENDPOINT`, so that needs one too: the server refuses `localhost` for
both. Local dependencies need the proxy described above for them. With your own dependencies, keep the
`STORAGE_PUBLIC_ENDPOINT` you have.

## Is it healthy?

`sh scripts/deploy.sh ps --all` answers for each container:

| Container | `healthy` means |
| --- | --- |
| `web` | It serves the application |
| `api` | It is ready: the database and Redis answer |
| `queue` | It takes jobs, and the database and Redis answer |

Readiness and liveness answer different questions. Ask the API for both:

```sh
sh scripts/deploy.sh exec api /app/healthcheck ready
sh scripts/deploy.sh exec api /app/healthcheck live
```

| Ready | Live | Do |
| --- | --- | --- |
| ok | ok | Nothing |
| 503 | ok | Restore the database or Redis. The API recovers by itself, so do not restart it. Signed-in users stay signed in |
| fails | fails | The process is the problem: read `sh scripts/deploy.sh logs api` |

A lost dependency shows as `unhealthy` after 15 to 30 seconds and as `healthy` a few seconds after it
returns. Docker restarts a container whose process ended, not one that is unhealthy.

When `make up` fails, it prints the last log lines. `invalid configuration` names the setting to correct.

## The queue

The API stays ready while the queue is down: changes are saved and their background work waits.
`make deploy-queue-status` tells the cases apart:

| Output | Meaning | Do |
| --- | --- | --- |
| `Consumer: running`, `Due now: 0` | Idle, or keeping up | Nothing |
| `Consumer: stopped` | Nothing takes work. `Due now` grows | `sh scripts/deploy.sh start queue`, or `make up` when the container is gone |
| `Consumer: running`, and `Oldest due for` grows | It cannot hand work on | Read `sh scripts/deploy.sh logs queue`, then `sh scripts/deploy.sh restart queue` |
| `Waiting for a retry` above 0 | Attempts failed, usually because of the mail server | Read the log for the cause. Five attempts are made |
| `Failed in the last 7 days` above 0 | Those were given up | The log names each with `outbox event failed` and a reason |

A killed queue counts as running for up to ten seconds.

`sh scripts/deploy.sh stop queue` lets running work finish for eight seconds and returns the rest, which
the next start takes at once. After a crash or `kill`, work that was running waits up to five minutes and
is then tried again. Nothing needs to be repeated by hand. A mail can arrive twice after a crash.

## The storage

The API stays ready while the storage is down: only transfers of files fail. `make deploy-storage-status` prints
the status, and `Storage: ready` means that the API reaches the bucket. An Administrator can read the same at
`/admin/storage` in the web application.

| Output | Do |
| --- | --- |
| `Storage: ready` | Nothing. If browsers still cannot transfer files, check `STORAGE_PUBLIC_ENDPOINT`, the address they use |
| `Storage: unreachable` | With local dependencies `sh scripts/deploy.sh start rustfs`, or `make up` when the container is gone. With your own, check the store and `STORAGE_ENDPOINT` |
| `Storage: misconfigured` | Correct the keys, the region or the bucket in `.env` and run `make up`. For a missing bucket run `make deploy-storage-init` |
| `Storage: not_configured` | Run `make setup`, which fills in the keys, then `make up` and `make deploy-storage-init`. With your own store, set its keys in `.env` first |

[Storage diagnostics](operations.md#storage-diagnostics) explains the numbers, how to find a fault of the address for
browsers and how a workspace gets room again. The limits are `STORAGE_MAX_FILE_MB` and `STORAGE_WORKSPACE_QUOTA_MB` in
`.env`. Run `make up` after you change them.

## Data and secrets

| Data | Default volume | Setting for a host path | Back it up |
| --- | --- | --- | --- |
| Accounts, content and pending work | `grindstone-deploy_postgres-data` | `POSTGRES_DATA` | Yes |
| Files | `grindstone-deploy_storage-data` | `STORAGE_DATA` | Yes, at the same time |
| Queue, throttles, ended sessions | `grindstone-deploy_redis-data` | `REDIS_DATA` | No. Pending work comes back from the database |

A host path must be absolute. The volumes survive `make down` and new containers.
`sh scripts/deploy.sh down --volumes` deletes them.

Keep a copy of `.env` too, apart from the backup, because together they open everything. Without it:

| Lost secret | Consequence |
| --- | --- |
| `OUTBOX_ENCRYPTION_KEY` | Pending work, such as unsent mail, is unreadable for good |
| `DB_PASSWORD` | The database stays closed until you set a new password in it |
| `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY` | Choose new ones. Local storage takes them at its next start |
| `JWT_SECRET` | Choose a new one. Users renew their session once |
| `SEED_ADMIN_PASSWORD` | None after the first seed, which is the only one that uses it |

### Back up while people work

For a release, use the same version when building the operator commands
and the API and queue image. For example, `make build image APPLICATION_VERSION=1.0.0`
sets the Go linker flag `-X grindstone/internal/version.Application=1.0.0`
and the Docker build argument `APPLICATION_VERSION=1.0.0`. Both default to
`dev` for a development checkout. Compare **System Health** with the version
in the backup manifest before restoring.

On a trusted operator host with PostgreSQL 18 client tools on PATH, run `make build` from the
same release as the installation. Run the commands from that directory with its `migrations/`
and `configs/`. The production API image has no `pg_dump`. For bundled services use an
operator environment on their private Compose network so the internal service names resolve.
Pass the API's production environment for creation, including `APP_ENV=production`, the database
and RustFS settings and the exact `OUTBOX_ENCRYPTION_KEY` the API and queue share.

Creation checks that this key authenticates every encrypted outbox payload,
webhook address and signing key in the database snapshot. A mismatch stops
creation and rotation before either repository changes. When none of those
records exist, only the fingerprint of the supplied key can be checked on recovery.

Generate another 32 random bytes as 64 hexadecimal characters in your secret manager for
`BACKUP_ENCRYPTION_KEY`. Inject it into the operator process only. Keep an independent recovery
copy of each key away from the staging and destination hosts. Record which secret versions
go with each backup ID. Retain those versions until the last corresponding copy expires.
Losing the backup key loses the entire copy. Losing the outbox key loses encrypted pending work.
On a recovery machine retrieve the two original values through the secret manager and export
them into the command's environment. Never put either in command arguments or a backup directory.

```sh
umask 077
export BACKUP_DIR=/var/lib/grindstone/backups
id=$(bin/grindstone backup create) || exit 1
bin/grindstone backup list
bin/grindstone backup verify "$id"
```

Use a private directory with space for the database dump and all confirmed files and generated
exports. The UTC recovery time marks the PostgreSQL snapshot shared by the dump, installation
settings and object inventory. Immutable object keys include files still in Trash. Unconfirmed
uploads, unrelated bucket contents, Redis and deployment configuration stay out. If cleanup
removes referenced bytes during copying, creation fails. Retry and investigate persistent
missing objects. Only completed copies appear under their UUID. After an interruption, remove
abandoned `.creating-*` directories only after confirming that no creation is running.

Copy the entire UUID directory off host and repeat verification there with `BACKUP_DIR` pointing
to its parent. Listing authenticates the encrypted manifest. Verification checks compatibility,
the outbox key fingerprint, authenticated AES-256-GCM chunks, lengths and SHA-256 checksums
offline. It never writes to the installation. Rehearse a restore separately.

### Schedule verified off-host copies

On the operator host, mount a filesystem from a separate machine at `/mnt/vault`. Use an
authenticated private connection and storage that supports file and directory sync and atomic
directory renames. On the **remote machine**, provision a private `grindstone` directory inside that
export. Leave the underlying local mount point empty and unwritable by the operator. Use
dedicated directories for this installation and key pair. Keep manual archives elsewhere.

Configure the scheduler account with the creation environment above, including the PostgreSQL
client path and separately supplied keys. Add these settings to its protected environment:

```sh
export BACKUP_REMOTE_DIR=/mnt/vault/grindstone
export BACKUP_RETENTION=720h
```

For example, on Linux use this operator crontab entry for 02:15 daily, adjusting the application
path and local time. Have your secret manager supply the environment to the scheduled process.
The mount check and lock prevent local fallback and overlapping scheduled runs.

```cron
15 2 * * * cd /opt/grindstone && mountpoint -q /mnt/vault && flock -n /var/lib/grindstone/rotate.lock bin/grindstone backup rotate
```

Run the same command once and monitor exit status and the age of the latest verified remote
copy. Grindstone requires an existing destination distinct from staging. It cannot determine
whether a directory resides on another machine. It copies encrypted parts into a hidden
directory, verifies them there with the operator's keys and publishes the UUID by rename.
Only then does it prune both repositories. A positive duration such as `720h` keeps the last
30 days relative to the newly transferred snapshot. Older authenticated recovery points
expire. Unreadable manifests need manual review. No deployment credentials or keys are sent
to the mount.

If transfer fails, pruning does not run. Fix the mount or space problem, then run
`bin/grindstone backup transfer "$id"` with the failed local ID to retry without another
snapshot. Remove abandoned `.transferring-*` directories only after checking no transfer is
active. From a separate recovery host, supply the keys independently, point `BACKUP_DIR` at the
remote repository and run `bin/grindstone backup verify "$id"` before rehearsing recovery.

#### Rotation rehearsal

Run `go test -v -count=1 -run '^TestBackup$/^rotation$' ./tests/migration`.
The disposable run invoked the scheduled command directly with separate local directories
standing in for staging and the mount. Offline verification found two objects and required
the backup key. A 24-hour retention window preserved two copies. With a one-nanosecond
window, a process file-size limit interrupted the next database transfer. Both previous
copies remained verifiable. Retrying that ID without the limit left one verified copy in
each directory. Test the actual cron environment and remote filesystem separately.

### Restore an encrypted backup

1. Keep the source and its volumes intact. Isolate the recovery network from users,
   outbound mail and webhooks. Keep the API and queue stopped. Use the release that
   created the backup, including its migrations and PostgreSQL 18 client tools.
2. Set the operator environment to a fresh PostgreSQL database, a dedicated empty
   Redis and a new private RustFS bucket. Initialize that bucket with the storage
   command. Skip migration and seeding. Recover both keys separately as above.
   Give the API and queue the recovered outbox key and a fresh JWT secret.
   Provide a private encrypted temporary volume in `TMPDIR` with room for the
   largest object. Restore unlinks each temporary file before writing plaintext.
3. Select a trusted copy by UUID and UTC recovery point. A database dump runs SQL
   with the restoring user's privileges. Use a dedicated database owner.

   ```sh
   bin/grindstone backup list
   bin/grindstone backup verify "$id" || exit 1
   bin/grindstone backup restore "$id" || exit 1
   ```

   Restore repeats verification before checking the empty targets. It imports the
   database in one transaction, checks settings and schema against the manifest,
   revokes every session and clears outstanding queue handoffs and worker claims.
   Scheduled retry times and finished events remain intact. It reads back every
   restored file to check the media type, length and SHA-256. Record the reported
   elapsed time, snapshot time, release, schema and object count.
4. Start only the API on the isolated network. Check readiness, sign in again,
   inspect admission settings, a named page version and a closed cycle. Compare a
   retained download with its known checksum and confirm a restricted account
   cannot get a link. Review changes since the snapshot, especially revoked access,
   public links, personal tokens and external deliveries. Reapply any lost revocations.
   Reconcile sends against recipients' records before starting the queue. A send
   that succeeded outside Grindstone before its acknowledgment can repeat.
5. Start the queue with test destinations for a rehearsal. Inspect Background Jobs
   and the Inbox for one pending effect and no repeats of completed work. Before
   cutover, stop the old writers and account for changes since the recovery point.
   Route traffic only after the recovered installation passes these checks.

If a step fails, keep the target offline. PostgreSQL and RustFS cannot commit
together. Discard only the isolated targets after checking their ownership and
repeat with fresh resources. Before cutover you can resume the intact source.
After new writes, preserve both installations and reconcile their differences
before switching back.

#### Rehearsal record

Run `go test -v -count=1 -run '^TestBackup$' ./tests/migration` on the host.
The disposable rehearsal of the development build at schema 62 restored one
retained object from `2026-12-30T22:29:50.806983Z` in 1.137 seconds, including
verification and readback. Service startup and API checks were separate.
The concurrent write was absent. The named revision, cycle result, admission
policy, file checksum and denied download matched the fixtures. Both old tokens
failed. The completed and pending assignments each ended with one completed
attempt and one notification. This small fixture does not estimate production
downtime or exercise a third-party mail or webhook recipient.

### Manual offline backup

With local dependencies, stop what writes, so that database and files match:

```sh
umask 077
mkdir backup
sh scripts/deploy.sh stop web api queue
sh scripts/deploy.sh exec -T postgres sh -c 'pg_dump --format custom -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > backup/database.dump
sh scripts/deploy.sh stop rustfs
sh scripts/deploy.sh run --rm --no-deps -T --user root --entrypoint tar rustfs -C /data -cf - . > backup/files.tar
make up
```

Copy `backup` to another machine. With your own dependencies, use their tools.

### Restore a manual offline backup

Into empty volumes, with the `.env` of the backup and the images that made it:

```sh
sh scripts/deploy.sh up --detach --wait postgres
sh scripts/deploy.sh exec -T postgres sh -c 'pg_restore --exit-on-error --single-transaction -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < backup/database.dump
sh scripts/deploy.sh run --rm --no-deps -T --user root --entrypoint tar rustfs -C /data -xpf - < backup/files.tar
make up
```

Then sign in and run `make deploy-queue-status`. Try a restore before you depend on the backup.

## Upgrade

1. Compare System Health, running image IDs and `make deploy-db-status` with the supported source.
   Keep both previous images, their manifest, the old checkout and a protected copy of its settings.
2. Check the destination images and schema path. Block incoming writes, drain jobs and stop
   the applications with `sh scripts/deploy.sh stop web api queue`.
3. Create and verify a matched backup using the source release. Check independent access to both
   keys and rehearse recovery before proceeding. Stop if verification or recovery fails.
4. Switch to the destination checkout with the existing `.env`, export the destination image tags
   and run `make setup`. It fills secrets that the release added.
5. Run `make deploy-db-migrate` from exactly one process.
6. Seed with the new image: `make deploy-db-seed`. It adds the starting roles, status categories, work item types,
   priorities and kinds of relationships to workspaces that are older than these. Without the roles nobody can rename a workspace or invite into it.
7. Run `make up`, which replaces the applications and keeps the dependencies.
8. Verify: `sh scripts/deploy.sh ps --all`, `make deploy-db-status`, sign in,
   `make deploy-queue-status`, `make deploy-storage-status` and open a file.

Before migration, switch back to the previous checkout, settings and verified image pair and run
`make up`. After migration do this only with explicit evidence of compatibility with the resulting
schema and data. Otherwise keep writes blocked and [restore the matched database and objects](#restore-an-encrypted-backup)
with the previous release and original keys. Reconcile any writes and deliveries since the snapshot
before reopening traffic. A down migration can delete data.

A new major version of PostgreSQL needs more: see [Upgrade PostgreSQL 16](postgresql-upgrade.md). Its
examples name development. Here the default volume is `grindstone-deploy_postgres-data`.

## Rehearsal of 27 December 2026

On Docker 29.9 for macOS (arm64), with generated secrets, project names of their own and free host ports
instead of 8000 and 9000. `go test -count=1 -v ./tests/deployment` repeats the first table in about four
minutes. It needs the tools of the [browser tests](development.md#browser-tests).

| Step | Local dependencies | External dependencies |
| --- | --- | --- |
| `make setup`, `make up` | Six healthy containers. Ports of `web` and `rustfs` on 127.0.0.1 only | Three healthy containers. Port of `web` only. Without database encryption `make up` failed and named `DB_SSLMODE` |
| Schema after the start | Every migration pending | Registration refused |
| Migrated | Every migration applied, administrator unknown | Registration still closed, with mail enabled |
| Seeded, storage prepared | Signed in through `web` in Chromium. No container left behind | The same |
| Setup and seed again, applications replaced | `.env` and schema unchanged, session went on, original password valid | Not repeated |
| Queue stopped | Exit code 0, `Consumer: stopped`, `Due now: 1`, API ready. After the start nothing waited | During a delivery: exit code 0 and the event due again. After the start one mail arrived |
| Queue frozen with `SIGSTOP` | `unhealthy`, API healthy. Healthy after `SIGCONT` | Not repeated |
| PostgreSQL, then Redis lost | Stopped: ready 503, live ok, same API process, session went on after the return | Paused, so that connections hang: the same |
| `make down`, `make up` | Session and account kept | Not repeated |

These steps were done by hand:

| Step | Outcome |
| --- | --- |
| Backup, then restore into empty volumes | Administrator signed in with the original password, a stored file was identical |
| Upgrade to an image with one more migration | Pending until `make deploy-db-migrate`. `make up` replaced the applications and kept PostgreSQL |
| Development without optional tools | Five containers. A change of the API was served after 4 seconds. A change of a page appeared in the open browser without a reload |
| Development with mail capture | Registration sent its verification mail to Mailpit |
| Development with the observability profile | Prometheus scraped the API, Jaeger listed its traces, Grafana had its dashboard |
