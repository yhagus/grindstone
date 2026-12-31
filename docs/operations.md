# Settings and operations

Every setting, and how the parts of an installation behave. [Install, upgrade and recover a deployment](installation.md) has the steps to run one.

## Live installation policy

Open **System → General Settings** as an Administrator to allow email and
browser notifications and choose [retention defaults for new workspaces](api.md#general-settings).
The API and worker read the policy from PostgreSQL without a restart. Members
can still work in their projects and use the inbox without either provider.

**Authentication** controls registration and local sign-in. The API refuses a
change that removes the last Administrator's sign-in route. **Public Sharing**
controls whether published links work. **Storage** sets upload limits.
Keep provider addresses, ports, credentials and keys in the deployment configuration.

## Configuration

`configs/config.yaml` holds the defaults below. The process environment
overrides them, then `.env` (`.env.test` under `APP_ENV=test`); production
ignores both files. `.env.example` lists every setting: secrets first,
optional secrets empty, and the remaining defaults commented out. `make setup`
fills in the required secrets. Durations
take units such as `30s`, `15m`, `24h` or `30d`; limits are
`<count>/<duration>`.

| Setting | Default | Purpose |
| --- | --- | --- |
| `APP_ENV` | `development` | `development`, `test` or `production`; read from the process environment only |
| `HTTP_ADDR` | `:8000` | HTTP listen address |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `DOCS_ENABLED` | on outside production | Serve `/docs` and `/openapi.json` |
| `REQUEST_TIMEOUT` | `10s` | Deadline of each HTTP and gRPC request; the throttle's Redis call gets a quarter of it |
| `JWT_SECRET` | required secret | Signs access tokens; 32 random bytes or more |
| `OUTBOX_ENCRYPTION_KEY` | required secret | Encrypts pending events, [webhook](api.md#outgoing-webhooks) addresses and signing keys, and what [public views](api.md#public-views) hand to readers for the next page; 32 random bytes as hex, kept across restarts |
| `DB_ADDR` | `127.0.0.1:5432` | Database host:port |
| `DB_USER` | `starter` | Database user |
| `DB_NAME` | `starter` | Database name |
| `DB_PASSWORD` | required secret | Database password |
| `DB_SSLMODE` | `disable` | Database TLS; production refuses `disable` except over loopback and for the bundled database |
| `DB_BUNDLED` | `false` | Whether the database is the container of `compose.deploy.local.yaml`, which sets it |
| `REDIS_ADDR` | `127.0.0.1:6379` | Redis host:port for revocation, throttling, cache, jobs and live updates |
| `REDIS_PASSWORD` | empty | What Redis asks for, sent without encryption; keep it in the environment. The Redis that Compose starts asks for it too |
| `SEED_ADMIN_EMAIL` | none | Administrator that `make db-seed` creates |
| `SEED_ADMIN_PASSWORD` | required secret for seeding | Initial administrator password, 8–128 characters |
| `ACCESS_TOKEN_TTL` | `15m` | Access token lifetime |
| `REFRESH_TOKEN_TTL` | `30d` | Sliding refresh lifetime |
| `SESSION_ABSOLUTE_TTL` | `90d` | Absolute login lifetime |
| `EMAIL_VERIFICATION_ENABLED` | `true` | Refuse login until the email is verified |
| `EMAIL_VERIFICATION_TTL` | `24h` | Verification link lifetime |
| `PASSWORD_RESET_TTL` | `1h` | Reset link lifetime |
| `INVITATION_TTL` | `7d` | Lifetime of an [invitation](api.md#invitations) to the installation or [into a workspace](api.md#members-and-invitations) |
| `CSRF_ENABLED` | `true` | Deny cross-site browser mutations |
| `CORS_ORIGINS` | `http://localhost:8000` | Comma-separated browser origins allowed to call the API from another address than its own |
| `TRUST_PROXY` | `false` | Take the client IP from `X-Forwarded-For`; enable only behind your proxy |
| `THROTTLE_LIMIT`, `THROTTLE_TTL` | `100`, `1m` | Requests per client IP across the API |
| `AUTH_THROTTLE_REGISTER` | `5/1m` | Registrations per IP, and separately accepted invitations |
| `AUTH_THROTTLE_LOGIN` | `10/1m` | Logins per IP |
| `AUTH_THROTTLE_MAIL` | `3/15m` | Forgot-password and resend-verification requests per IP |
| `AUTH_THROTTLE_RESET` | `10/15m` | Password resets per IP |
| `PUBLIC_THROTTLE_READ` | `120/1m` | [Public pages](api.md#public-pages) that an IP without an account reads, and separately the files on them, the pages of [public views](api.md#public-views) and the [public intake forms](api.md#public-intake-forms). Without Redis they answer 503, and so does whatever people without an account send. People behind one address share it, so raise it when many read there |
| `PUBLIC_THROTTLE_SUBMIT` | `20/10m` | Requests through [public intake forms](api.md#public-intake-forms) that an IP without an account sends, and separately those with files that it finishes. Refused ones count |
| `PUBLIC_THROTTLE_UPLOAD` | `60/10m` | Files for these requests that an IP reserves room for, and separately those that it confirms. A request can have 10 |
| `PUBLIC_THROTTLE_FORM` | `300/1h` | Requests without an account that one form takes from everybody together, whatever their IP. It counts what PostgreSQL holds, not Redis |
| `WORKER_CONCURRENCY` | `10` | Background jobs a worker process runs at once, 1–1000 |
| `OUTBOX_DISPATCH_INTERVAL` | `1s` | How often pending events are handed to Redis, 1s–1h |
| `TRASH_CLEANUP_INTERVAL` | `1h` | How often expired deletions are looked for, 1s–24h |
| `REMINDER_DISPATCH_INTERVAL` | `1s` | How often [reminders](api.md#reminders) that are due and [intake requests](api.md#triage) whose snooze is over are looked for, 1s–1h |
| `RECURRENCE_DISPATCH_INTERVAL` | `1s` | How often workers look for [recurring work items](api.md#recurring-work-items) and [reports](file-exports.md#reports-and-schedules) that are due, 1s–1h |
| `NOTIFICATION_INTERVAL` | `1m` | How often [due dates](api.md#approaching-due-dates) and [digests](api.md#notification-settings) are looked for, 1s–1h |
| `EXPORT_TTL` | `7d` | Retention of [work item, report and audit files](file-exports.md) from the time of the request |
| `EXPORT_MAX_ROWS` | `20000` | Maximum rows in a work item or audit file, report summary or report details, 1–100000 |
| `TIMESHEET_EXPORT_TTL` | `7d` | How long the file of a [timesheet](api.md#timesheets) stays |
| `TIMESHEET_MAX_ROWS` | `20000` | Rows of the largest [timesheet](api.md#timesheets), 1–100000. A worker generates one file at a time, and a PDF of 20000 rows takes some 200 MB of memory |
| `PAGE_MAX_SIZE_KB` | `2048` | What the document of one [page](api.md#writing-on-pages) can hold, 16–16384 |
| `PAGE_MESSAGE_LIMIT` | `600/10s` | Messages of one connection to a page: edits and moves of the cursor |
| `PAGE_COMPACT_AFTER` | `500` | How many edits a page gathers before a worker joins them, 1–100000 |
| `PAGE_UPKEEP_INTERVAL` | `2s` | How often pages with new edits are looked for, 1s–1h |
| `PAGE_VERSION_AFTER` | `10m` | How long after an edit an automatic [version](api.md#page-versions) of the page follows, 1s–24h |
| `PAGE_VERSION_AFTER_EDITS` | `2000` | How many edits lead to one before, 1–1000000 |
| `PAGE_VERSION_INTERVAL` | `1m` | How often pages that need a version or have expired ones are looked for, 1s–1h |
| `PAGE_EXPORT_CONCURRENCY` | `2` | How many [exports of pages](api.md#exports-of-pages) a server writes at once, 1–100 |
| `PAGE_EXPORT_MAX_MB` | `50` | What one exported file can hold, 1–500. It is held in memory |
| `PAGE_EXPORT_IMAGES_MB` | `50` | What the images for one export can hold together, 1–500 |
| `PAGE_EXPORT_IMAGE_MEGAPIXELS` | `25` | How large an image can be to appear in a PDF, 1–200. Each million pixels takes up to 8 MB of memory |
| `MAIL_MODE` | `smtp` | `smtp` delivers through `SMTP_ADDR`; `local` runs [without a mail server](#without-a-mail-server) |
| `SMTP_ADDR` | `127.0.0.1:1025` | SMTP host:port, required in `smtp` mode; the default is the local Mailpit |
| `SMTP_USERNAME`, `SMTP_PASSWORD` | empty | SMTP credentials, set together; keep the password in the environment |
| `MAIL_FROM` | `Starter <no-reply@example.test>` | Sender of every mail |
| `WEB_APP_URL` | `http://localhost:8000` | Frontend that mailed links open, and the only origin whose pages may transfer files |
| `VAPID_PRIVATE_KEY` | empty (off) | Turns on [browser push](#browser-push): 32 random bytes in hex |
| `VAPID_SUBJECT` | empty (`MAIL_FROM`) | Where push services reach you, a `mailto:` or `https:` URL |
| `PUSH_ALLOWED_NETWORKS` | empty | CIDR prefixes of private networks that push messages may go to |
| `STORAGE_ENDPOINT` | `http://127.0.0.1:9000` | Object storage as the server reaches it |
| `STORAGE_PUBLIC_ENDPOINT` | `http://localhost:9000` | Object storage as browsers reach it, in signed links |
| `STORAGE_REGION` | `us-east-1` | Region of the object storage |
| `STORAGE_BUCKET` | `grindstone` | Bucket for private files |
| `STORAGE_MAX_FILE_MB` | `100` | Largest attached file, 1–5000. 1 MB is 1048576 bytes |
| `STORAGE_WORKSPACE_QUOTA_MB` | `10240` | Room for the files of each workspace, 1–1000000000 |
| `STORAGE_ALLOWED_TYPES` | common images, PDF, text, CSV, Markdown, JSON, ZIP, office documents, MP4 and WebM | Comma-separated media types that members can attach, without wildcards. The type is what the browser says, not what the bytes hold |
| `STORAGE_UPLOAD_EXPIRY` | `1h` | How long an upload keeps its room without a confirmation, and how old an object without a record has to be at least before the [cleanup](#cleanup-of-the-object-storage) removes it, 1s–24h |
| `STORAGE_CLEANUP_INTERVAL` | `1h` | How often files without a use are [looked for](#cleanup-of-the-object-storage), 1s–24h |
| `STORAGE_ACCESS_KEY` | required secret for storage | Object storage access key |
| `STORAGE_SECRET_KEY` | required secret for storage | Object storage secret key |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | empty (off) | OTLP/HTTP collector for traces |
| `METRICS_ENABLED` | `false` | Serve Prometheus `/metrics` |
| `METRICS_TOKEN` | empty | Bearer token for `/metrics`, 24 characters or more |
| `METRICS_ALLOWED_NETWORKS` | `127.0.0.0/8,::1/128` | CIDR prefixes that may scrape without the token |

Every command checks the `STORAGE_*` settings once one of the two keys is set.
Without the keys the server runs, but nobody can attach a file. Production refuses a local
`STORAGE_PUBLIC_ENDPOINT`, except with `MAIL_MODE=local`.

The generated `.env` enables metrics for the observability profile and
widens `METRICS_ALLOWED_NETWORKS` to the Docker network. Under
`APP_ENV=production` startup also refuses the development defaults that
cannot work in a deployment: `DB_SSLMODE=disable` unless `DB_ADDR` is a
loopback address such as a database proxy, or `postgres:5432` with
`DB_BUNDLED=true`; a local or example host in `WEB_APP_URL`, or in
`CORS_ORIGINS` other than the origin of `WEB_APP_URL`; Mailpit on a loopback `SMTP_ADDR`, and
an example domain (`example.test`, `example.com`, `localhost`) in
`MAIL_FROM`, `SEED_ADMIN_EMAIL` or, with a key for push, `VAPID_SUBJECT`. With `MAIL_MODE=local` the rules for
`WEB_APP_URL`, `SMTP_ADDR`, `MAIL_FROM` and `SEED_ADMIN_EMAIL` do not apply,
because no mail leaves the installation.

## Production images

[Install, upgrade and recover a deployment](installation.md) runs these
images with Docker Compose. This section is for another way to run them.

`make image` builds a distroless image (override the tag with `IMAGE=`)
holding every command below `cmd/` and `configs/`, and in `/app/licenses` the
licenses for the DejaVu and Unifont fonts in page, timesheet and report PDFs. It
runs as a non-root user with `APP_ENV=production`, so it refuses to start
with missing secrets, placeholders or development defaults, and ignores
`.env`. Supply settings through the environment, for example
`docker run --env-file prod.env IMAGE`:

```sh
docker run --rm --env-file prod.env --entrypoint /app/migrate IMAGE up
docker run --rm --env-file prod.env --entrypoint /app/seed IMAGE
docker run --rm --env-file prod.env --entrypoint /app/storage IMAGE init
docker run -d --env-file prod.env --stop-timeout 25 -p 8000:8000 IMAGE api
docker run -d --env-file prod.env --stop-timeout 25 IMAGE worker
```

Run migrations before starting a new release. Without an argument the
server runs the API and workers in one process; `api` and `worker` let you
scale them separately. Route traffic on `/readyz`, restart on `/livez`.
Inside a container `/app/healthcheck ready`, `live` and `worker` ask the same
of the API and of a worker, which has no port. Stop
containers with SIGTERM (`docker stop`) so requests and jobs drain.
Allow 25 seconds before the kill, as above or with `stop_grace_period` in
Compose: see [Background processing](#background-processing).

`make web-image` builds the web application (override the tag with
`WEB_IMAGE=`): its static files on nginx, as a non-root user on port 8080.
One image serves both arrangements below, because it reads the addresses when
its container starts.

### One address or two hosts

By default the browser uses one address. The web container serves the
application there and forwards `/api`, WebSockets included, to the API at
`API_UPSTREAM`, which is `api:8000` unless you set it:

```sh
docker network create grindstone
docker run -d --name api --network grindstone --env-file prod.env -e TRUST_PROXY=true IMAGE api
docker run -d --name web --network grindstone -p 127.0.0.1:8000:8080 WEB_IMAGE
```

Publish no port for the API here: `TRUST_PROXY=true` makes it believe the
client address that the web container sends, and anyone who reaches the API
directly could send another. With your own proxy in front of the web container,
also set its `TRUSTED_PROXIES`, or all visitors count as one: see
[Behind your own proxy](installation.md#behind-your-own-proxy).

The application and the API can also have a host each on the same site, such
as `app.example.com` and `api.example.com` behind your own proxy. Then tell
the browser where the API is:

```sh
docker run -d --name web -p 127.0.0.1:8000:8080 \
  -e NUXT_PUBLIC_API_BASE_URL=https://api.example.com WEB_IMAGE
```

| Setting of the API | One address | A host each |
| --- | --- | --- |
| `WEB_APP_URL` | that address | `https://app.example.com` |
| `CORS_ORIGINS` | empty | `https://app.example.com` |

Set `CORS_ORIGINS` in both cases, because production refuses its local
default. Pages of any other origin can neither use a session nor read an
answer. Those of a listed one can also read the headers `Content-Disposition` and
`Retry-After`. The hosts must share a site: the refresh cookie is `SameSite=Strict`.

Production also marks that cookie `Secure`, so browsers keep it only over
HTTPS. Chromium makes an exception for `localhost`: the tests sign in there
over plain HTTP, with `APP_ENV=production` and `MAIL_MODE=local`. Other
browsers may not, Safari in particular. Any other name or address, such as
`http://192.168.1.10:8000`, needs HTTPS to keep a user signed in.

[`web/README.md`](../web/README.md#deployment) describes the settings and limits
of the web container.

## Health and caching

Use `/livez` to check the process and `/readyz` to route traffic.
Both `/readyz` and `/health` return 200 when the database and Redis respond,
or 503 with `SERVICE_UNAVAILABLE` if either dependency is down.
Set `REDIS_ADDR` to override the local Redis address (`127.0.0.1:6379`).
The local Redis container listens on loopback and asks for `REDIS_PASSWORD`
when that is set.
[Redis and queued work](#redis-and-queued-work) covers its data and memory.
Inject `biz.Cache` only where needed. Queries bypass the cache by default.

Overview and **System Health** (`/admin/health`) work without monitoring.
Check again after starting the worker. It reports to Redis every five seconds
and a killed process may stay visible for ten seconds. An idle consumer is
ready to take work. If no consumer reports, check the worker and its Redis
connection even when the API is ready. Storage reports confirmed bytes and
active reservations separately. If authentication cannot reach the database
or Redis, use the public probes above until access recovers.

To follow a request, find its `X-Request-ID` in the API logs as `request_id`.
Each `outbox event staged` line gives one `event_id`. A rollback can discard
a staged event. Match that ID to Background Jobs, worker delivery logs and,
when tracing is enabled, `outbox.event_id` on an `outbox.deliver` span.
Request and job IDs stay out of metric labels. Use opaque request IDs, as
they also appear in the audit history.

## PostgreSQL

Tests, and development without [shared services](development.md#shared-services),
run the PostgreSQL version in `deploy/compose/dependencies.yaml`. The database is in the volume
`postgres-data`. To keep it elsewhere, set `POSTGRES_DATA` in `.env` to an
absolute host path. It survives a replaced container and
`docker compose down`, but `docker compose down --volumes` deletes the volume.

A database from before version 18 is not converted, and in development it is
in an unnamed volume that `docker volume prune` can delete.
[Upgrade PostgreSQL 16 and recover](postgresql-upgrade.md) explains how
to find it and move it with `make db-backup` and `make db-restore`. To start
with an empty database instead, run `make db-migrate` and `make db-seed`.

Run `make db-status` to list pending and applied Goose migrations.
Run `make db-migrate` after pulling new migrations. Server startup never
changes the schema. Back up your data before `make db-rollback`, which
undoes the last migration and can drop tables. Run migrations from one
process at a time. For an external database set DB_ADDR (host:port),
DB_NAME, DB_USER, DB_PASSWORD and DB_SSLMODE (use verify-full with a
trusted certificate). Check these settings if /health returns 503.

## Object storage

Files are private objects in an S3-compatible store. Compose runs RustFS, or
point the `STORAGE_*` settings at a store of your own. The server uses
`STORAGE_ENDPOINT`. Browsers transfer the bytes themselves, at
`STORAGE_PUBLIC_ENDPOINT`, through links that the server signs for that
address. A download link works for 60 seconds at most and an upload link for
five minutes. A transfer that started in time may finish. A link contains the
access key's ID, never the secret key.

`make storage-init` creates the bucket if needed, blocks public access, lets
only pages of `WEB_APP_URL` transfer files, and fails when a request without
credentials can still read an object. It keeps the objects of an existing
bucket but replaces its cross-origin rules. Run it again after you change
`WEB_APP_URL` or the store; no server start does it. Its keys must be allowed to
create the bucket and change these settings. On a store without the S3 operation
`PutPublicAccessBlock` it refuses a bucket that has a policy.

A store without the S3 operation `PutBucketCors`, such as MinIO, keeps its
cross-origin rules elsewhere. `make storage-init` then succeeds with a warning,
and browsers can transfer files only if the settings of the store allow the
origin of `WEB_APP_URL`. For MinIO that is `MINIO_API_CORS_ALLOW_ORIGIN`, which
allows every origin by default.

RustFS keeps its data in the volume `storage-data`. To keep it elsewhere, set
`STORAGE_DATA` in `.env` to an absolute host path. The container gives that
directory to its user, `10001`. After you restore a copy, give the files in it to
that user too. The data survives a replaced container and `docker compose down`,
but `docker compose down --volumes` deletes the volume. The console is off.

### Storage diagnostics

`GET /api/v1/storage/diagnostics` shows an Administrator with the permission `storage:read` how the storage is
doing. The web application shows it at `/admin/storage`. `make storage-status`, or `/app/storage status` in the production image, prints a summary without a browser and
ends with an error unless the storage is ready. Both name workspaces, but no file, work item, link or key.

| Field | Holds |
| --- | --- |
| `status`, `checkedAt` | What the store answered just now. A store that is not ready is no failed request |
| `usage.complete` | Confirmed files and their bytes |
| `usage.pending` | Uploads on their way and the bytes reserved for them |
| `usage.reclaimable` | What the next [cleanup](#cleanup-of-the-object-storage) removes. An upload counts here six minutes after its reservation ended. Confirmed files without a work item are in `complete` too |
| `usage.failed` | Uploads that failed size or media type verification and still await cleanup |
| `usage.abandoned` | Other expired or cancelled reservations that still await cleanup |
| `usage.expiredExports` | Expired export records, including those that never produced a file |
| `projects` | Used bytes by workspace and current project identifier. Each project counts a shared file once. Workspace templates and ownerless files need no project |
| `limits` | Allowed media types, the largest file and the quota of each workspace. Absent without the storage keys |
| `workspaces` | Every workspace using storage, largest first, with `id`, `name` and `usedBytes` |

The numbers come from PostgreSQL, so an outage of the store does not change them. The server asks the store once
and waits three seconds at most:

| `status` | Means | Do |
| --- | --- | --- |
| `ready` | The server reaches the bucket at `STORAGE_ENDPOINT` with its keys | Nothing. If transfers still fail in browsers, see below |
| `unreachable` | No answer at `STORAGE_ENDPOINT`, or one that the store cannot work now | Start the store, or correct the address or the network. Lists of files keep working, and transfers continue without a restart of the server |
| `misconfigured` | The store refuses the keys or has no such bucket | Compare `STORAGE_ACCESS_KEY`, `STORAGE_SECRET_KEY`, `STORAGE_REGION` and `STORAGE_BUCKET` with the store, and the clocks of both. Restart the server after a change. For a missing bucket run `make storage-init` |
| `not_configured` | The storage keys are empty, so nobody can add a file | Run `make setup`, or set the keys of your store, and restart the server |

The cause is in the log as `object storage failed`, without a key or a link. The command prints it too.

The status is about `STORAGE_ENDPOINT` only. When it is `ready` and browsers still cannot transfer files, the
fault is at `STORAGE_PUBLIC_ENDPOINT`: its address, its certificate, a proxy in front of it or the cross-origin
rules. Step 2 of [Checking a store](#checking-a-store) finds out which.

A workspace whose quota is used up gets room again when uploads expire, and when deleted work items are purged from
the [Trash](api.md#trash) and the [cleanup](#cleanup-of-the-object-storage) has removed their files. A work item in the Trash
keeps its room. Administrators with `settings:update` can change the limits and queue cleanup on this page.

`PUT /api/v1/storage/policy` replaces all three limits together. For example,
`{"maxFileMb":25,"workspaceQuotaMb":2048,"allowedTypes":["image/png","text/plain"]}`
allows PNG and plain text files up to 25 MB and gives each workspace 2 GB.
Use whole MB within the ranges of the deployment settings and 1–256 distinct lowercase media types without wildcards.
The saved values override `STORAGE_MAX_FILE_MB`, `STORAGE_WORKSPACE_QUOTA_MB` and `STORAGE_ALLOWED_TYPES` across
restarts. They apply from the next reservation. Existing files and reservations keep their room.

`POST /api/v1/storage/cleanup` schedules the same work as the periodic cleanup. A successful response
means the jobs entered the queue. Use **Check again** to follow the totals. Failed and abandoned transfers
include those still inside the six-minute safety window. Only after it passes do they also count as reclaimable.
Workers recheck ownership and retention before removing files. Repeating cleanup is safe.

### Checking a store

`go test -count=1 ./tests/storage` checks the RustFS version that Compose pins,
in Chromium and with a replaced container. It needs the tools of the
[browser tests](development.md#browser-tests) and touches no other store.

Check your installation, or a store of your own, in this order. Set the
`STORAGE_*` and `WEB_APP_URL` values of the installation in your shell first.

1. From the server's network, run `make storage-init`, or `/app/storage init` in
   the production image. Success proves the internal address, the keys and that
   the bucket is private.
2. From a computer that uses the application, ask the public address for an
   object without credentials, then for permission to upload from the frontend:

   ```sh
   curl -i "$STORAGE_PUBLIC_ENDPOINT/$STORAGE_BUCKET/check.txt"
   curl -i -X OPTIONS -H "Origin: $WEB_APP_URL" -H "Access-Control-Request-Method: PUT" \
     "$STORAGE_PUBLIC_ENDPOINT/$STORAGE_BUCKET/check.txt"
   ```

   The first must answer 403. The second must answer 200 or 204 with your
   frontend in `Access-Control-Allow-Origin`. A proxy in front of the store must
   keep the `Host` header, which every signature covers.
3. Store an object, replace the storage container or restart your store, and read
   the object again. `curl` signs these requests, and reads the keys from standard
   input to keep them out of the process list:

   ```sh
   signed() {
     printf 'user = "%s:%s"\n' "$STORAGE_ACCESS_KEY" "$STORAGE_SECRET_KEY" |
       curl -K - -fsS --aws-sigv4 "aws:amz:$STORAGE_REGION:s3" "$@"
   }
   date > check.txt
   signed -T check.txt "$STORAGE_PUBLIC_ENDPOINT/$STORAGE_BUCKET/check.txt"
   docker compose up -d --wait --force-recreate rustfs
   signed "$STORAGE_PUBLIC_ENDPOINT/$STORAGE_BUCKET/check.txt" | diff check.txt - && echo same
   signed -X DELETE "$STORAGE_PUBLIC_ENDPOINT/$STORAGE_BUCKET/check.txt"
   ```

## Background processing

`go run ./cmd/server` serves the API and runs background workers in one
process. Run `go run ./cmd/server api` and `go run ./cmd/server worker` to
scale them separately. The API only records events: they stay pending until a
worker runs. Mail and other critical events are committed to the
`outbox_events` table with the business change, then a worker hands their IDs to
Redis and handles them, so a Redis outage only delays them. Keep
`OUTBOX_ENCRYPTION_KEY` stable. Losing it makes both pending events and saved webhook
addresses and signing keys unreadable. Recreate affected receivers if you lose the key. Tune WORKER_CONCURRENCY and OUTBOX_DISPATCH_INTERVAL in
configs/config.yaml.

An event gets five attempts, 10s apart and doubling. An attempt whose worker
crashed counts too, and its event is due again after five minutes. An event
that gives up ends in the state `failed` with a reason in `last_error`, and the
worker logs `outbox event failed`. In **Administrator → Background Jobs**,
filter by state and expand a job to see delivery attempts. A scheduled event
waits for its next delivery time. A pending event awaits handoff or pickup.
Processing means a worker holds the claim. A lost claim's duration runs to the
time another worker recovered it. Individual attempt results start at migration 62. The dashboard also
shows the number of earlier attempts retained in the delivery counter.

Cancel a pending job only before its first claim. Jobs with separate run
records such as automations, webhooks and exports must finish through their
own handlers and cannot be cancelled here. Resolve the cause of a
failure before retrying. The dashboard offers one new series of attempts for
exhausted inbox notifications, which use the same event ID to prevent duplicates.
Only those retryable failures keep their encrypted inputs. Other terminal jobs
erase their inputs at once. The dispatcher removes finished jobs and their
history after seven days. Mail and external deliveries can be ambiguous after
a crash and have no manual retry here. Use the subscription for webhook redelivery.

Background Jobs and System Health include trash purges, file reclamation,
storage sweeps, page upkeep and page version maintenance once a worker starts
them. These jobs carry no manual controls. The queue retries failed attempts
automatically and the dashboard groups them by task ID. If a worker disappears,
its attempt shows as lost when the next attempt starts or its deadline passes.
Maintenance history follows the same seven-day retention as delivery history.

[Outgoing webhooks](api.md#outgoing-webhooks) need no additional service.
A worker transfers committed `webhook_events` into the outbox, one job per
delivery or manual redelivery. The worker needs DNS and direct outbound HTTPS
on port 443 to public addresses. Restrict egress at the network boundary too.
No push network exceptions apply to webhooks. Delivery attempts remain with
their subscription after the outbox job expires.

On SIGTERM a worker takes no new jobs and gives running ones 8 seconds. It then
interrupts them and returns their events, which the next worker takes at once
without a lost attempt. The process ends within 20 seconds.

To add an event, record it with `biz.Outbox.Record` inside the transaction of
the change, and register a `biz.OutboxHandler` for its kind in `newWorker` in
`cmd/server/main.go`. The same event can arrive twice, so a handler stores its
effect under the event ID. `cmd/server/fixture.go` is an example that only
`tests/queue` builds, with the tag `eventfixture`. An external system can deduplicate only if it accepts that
ID: SMTP does not, so a crash at the wrong moment sends a mail twice.

An event whose recipient has [quiet hours](api.md#notification-settings) goes back to `pending` until they end and keeps its attempts. `make queue-status` counts it among those that wait
for their next attempt.

### Cleanup of the Trash

Every `TRASH_CLEANUP_INTERVAL` a worker looks in PostgreSQL for [deletions](api.md#trash) whose retention is over
and hands their IDs to Redis. The task locks the workspace, checks again and purges in one transaction. A
repeated task therefore does nothing, and a lost one is replaced in the next round. An archived project is no
deletion and never expires. `jobs_total` counts the tasks as `trash_purge`.

### Upkeep of pages

Every `PAGE_UPKEEP_INTERVAL` a worker looks in PostgreSQL for [pages](api.md#writing-on-pages) with new edits and hands their IDs to Redis. The task
brings the text for searches up to date, tells whom the page newly [mentions](api.md#discussions-of-pages), and notes where the passages of threads and work items are. Once a page has `PAGE_COMPACT_AFTER` edits, it also joins them into a snapshot, after it checked
that the snapshot has the same content. People can write meanwhile. The passages come last and lock nothing on the page, so a failure there keeps neither the search nor the mentions. A repeated task does no harm, and a lost one is replaced in the next round.
Joining drops deleted text for good, and `revision` stays. `jobs_total` counts the tasks as `page_upkeep`.

### Upkeep of page versions

Every `PAGE_VERSION_INTERVAL` a worker looks in PostgreSQL for pages that need an automatic [version](api.md#page-versions) or have expired ones, and hands their IDs to
Redis. The task locks the document of the page, looks again and does both in one transaction. Workers that take the same page therefore make one
version, and a lost task is replaced in the next round. The rows of `page_replacements` go after the same retention. It never changes what is on the page. The log names a page whose versions expired.
`jobs_total` counts the tasks as `page_versions`.

### Cleanup of the object storage

With the storage keys set, a worker looks every `STORAGE_CLEANUP_INTERVAL` for what nobody needs in the
[object storage](#object-storage):

| What | Goes when | Its room in the quota |
| --- | --- | --- |
| An upload that nobody confirmed, with its reservation | Six minutes after the reservation ended, when no upload link works any more | Free since the reservation ended |
| An [intake request](api.md#intake) that its author, with or [without an account](api.md#public-intake-forms), did not submit | 24 hours after it was made. Its files follow in the next round | Free once the bytes are gone |
| A confirmed file that no work item, page, page template or intake request has any more, not even in the Trash | In the next round after the purge | Free once the bytes are gone |
| An expired [timesheet](api.md#timesheets), [report, work item or audit file](file-exports.md) | In the next round | It took none |
| An object below `exports/` that no record names, such as the file of somebody who left | It is older than 90 seconds | It took none |
| An object below `uploads/` or `files/` that no record names, such as the rest of a confirmation that crashed | It is older than `STORAGE_UPLOAD_EXPIRY` and than twice `REQUEST_TIMEOUT` | It took none |

Each file is a task in Redis that locks its record, looks again, removes the bytes and then the record. When the store
does not answer, the record and its room stay as they are and the next round tries again. Repeated tasks do nothing.
`jobs_total` counts the tasks as `file_reclaim` and the searches for objects without a record as `storage_sweep`.

- Keep the clocks of the workers and the store in step, and give the API and the workers the same `REQUEST_TIMEOUT`. A
  confirmation copies the bytes before it records them, and only the age of a copy tells that it is lost.
- Give each installation a bucket of its own. The cleanup removes the files of another one, because its own database
  does not name them. Objects outside `uploads/`, `files/` and `exports/` are left alone.
- Files that an older copy of the database does not name are lost once a worker runs with it. Stop the workers while you
  restore a backup, and start them when the database and the bucket belong together again. The same holds after a rollback
  of a migration that added attachments, those of pages and intake requests included.

### Redis and queued work

The Redis container writes every change to an append-only file, so queued jobs
survive its replacement. The file is in the volume `redis-data`. Set
`REDIS_DATA` in `.env` to an absolute host path to keep it there.

Jobs share Redis with throttles, revocations and cached values. At 256 MB the
policy `volatile-lru` evicts only keys with a lifetime, which jobs do not have.
A Redis of your own needs persistence and the policy `volatile-lru` or
`noeviction`. A worker logs `Redis can evict queued jobs` when it finds an
`allkeys-` policy. An evicted job is not lost, because its event returns to the
queue, but only after five minutes. A purge or a cleanup of the storage returns in the next round.

## Mail

Workers send verification, password reset and password change mail over
SMTP, and the [notifications](api.md#notification-settings) that members chose to get by mail. In development the Compose profile `mail` runs Mailpit, which captures
every message at http://localhost:8025 instead of delivering it. For a real provider set
SMTP_ADDR (host:port), SMTP_USERNAME and SMTP_PASSWORD; the connection
upgrades with STARTTLS when the server offers it, and credentials are
sent only over TLS or to localhost. MAIL_FROM sets the sender and
WEB_APP_URL the frontend that mailed links open
(`/verify-email?token=...`, `/reset-password?token=...`).

Mail is in English or Bahasa Indonesia. The language is the one in the
[preferences](api.md#preferences) of the recipient. Without one, it is the language that the
`Accept-Language` header of the request that causes the mail prefers, such as
`id-ID,id;q=0.9,en;q=0.8`, and English when the header is missing or names
neither. Regions do not matter. The outbox keeps the language with the mail, and
the name of the user stays as they wrote it. API messages are always in English.

Templates live in `internal/mail/templates/<language>` as plain-text and HTML
pairs around one `layout.html`, and the subjects in `internal/mail/smtp.go`. The
server does not start when a mail lacks a subject or a template in one of the
languages of `internal/biz/language.go`.

Each mail gets five attempts, 10s apart and doubling. A rejected
recipient fails at once, and links that expired or were replaced are
never sent. Delivery is at least once: if a worker stops after the SMTP
server accepted a message but before recording it, the message is sent
again. Duplicates share a Message-ID derived from the outbox event ID.

While the mail server is down, the worker logs each failed attempt as
`outbox send failed` with its cause, and accounts that have not verified their
address still cannot sign in.

### Without a mail server

Set `MAIL_MODE=local` to run without one. The seeded administrator is verified,
so they can sign in. Visitors cannot register, whatever
[mode](api.md#admission) is saved, because nobody could verify their address; an
administrator hands out [invitations](api.md#invitations) or creates accounts through
`POST /api/v1/users`.
The worker logs mail that an operation asks for as undeliverable and erases it,
so it is not sent later either. An empty `SMTP_ADDR` alone does not select this
mode: the server then refuses to start.

## Browser push

Members can get notifications in a browser that is closed. The messages leave through the push service of the browser maker, so this is off until you set `VAPID_PRIVATE_KEY`, for example to the output of
`openssl rand -hex 32`. Keep the key: browsers subscribe for it, and with another one each has to subscribe again. The API and the worker need the same.

A client subscribes with `channels.pushPublicKey` of the [notification settings](api.md#notification-settings) as `applicationServerKey` and sends the `endpoint` and `keys` of `PushSubscription.toJSON()` to
`PUT /api/v1/auth/push-subscription`. `DELETE` on the same path ends the subscription. It belongs to the session: a sign-out, a revocation and the end of the session take it along, and
another session that brings the same endpoint takes it over. An endpoint that answers 404 or 410 is removed.

The service worker gets JSON that only the browser can decrypt:

`{"title": "ATL-142", "body": "Ada mentioned you", "language": "en", "url": "https://…/acme/work-items/ATL-142?comment=…", "tag": "<notification ID>"}`

A push service keeps a message for a day. A message that is sent again has the same `Topic` and `tag`, so one replaces the other.

The endpoint is an address that a client chooses. The worker therefore connects only over https, follows no redirect, uses no proxy, and refuses loopback, private and other special addresses
after the name is resolved. `PUSH_ALLOWED_NETWORKS` makes exceptions, such as for a push service in your own network. Messages are encrypted and signed by
[webpush-go](https://github.com/SherClockHolmes/webpush-go), which needs only modules that the server has already.

## Observability

Every HTTP and gRPC response carries an `X-Request-ID` (a valid one sent
by the caller is kept). Log lines written with a request or job context
include `request_id`, `trace_id` and `span_id`, and incoming W3C
`traceparent` headers continue the caller's trace. No telemetry backend
is needed to start. A connection for [live updates](api.md#live-updates) counts as one short request
of the operation `live`, one to a [page](api.md#writing-on-pages) as `page_live`, and its end is a debug line.

Set OTEL_EXPORTER_OTLP_ENDPOINT to an OTLP/HTTP collector to export
traces; it is empty, so disabled, by default. The standard `OTEL_*`
variables such as OTEL_TRACES_SAMPLER and OTEL_SERVICE_NAME also apply.

METRICS_ENABLED serves Prometheus metrics at `/metrics`: request rate,
latency and outcome by transport and operation (`server_requests_total`,
`server_request_duration_seconds`) and background jobs
(`jobs_total`, `job_duration_seconds`). `page_edits_total` counts the edits of open pages as
`stored`, `duplicate`, `refused` or `error`. A scrape needs
`Authorization: Bearer <METRICS_TOKEN>` or must come directly, not
through a proxy, from METRICS_ALLOWED_NETWORKS. Production defaults to
disabled and loopback only; keep METRICS_TOKEN in the environment.

`make observability` starts the optional Compose profile: Grafana with
the application dashboard at http://localhost:3001, Prometheus at
http://localhost:9090, Jaeger at http://localhost:16686 and an
OpenTelemetry Collector on ports 4317 and 4318. Then set
OTEL_EXPORTER_OTLP_ENDPOINT in .env to http://127.0.0.1:4318, or to
http://otel-collector:4318 when the application runs in Compose, and
restart it. Prometheus scrapes the server at `app:8000` inside Compose; if a target
stays down, add the address it scrapes from to METRICS_ALLOWED_NETWORKS.

## Audit records

An Administrator with `audit:export` can [download the installation audit history](file-exports.md#installation-audit).
Look for `audit.export`, `work_item.export` and `report.export` for file requests.
Successful requests record the format and export ID. Schedule changes use
`report.schedule`, `report.schedule_update` and `report.schedule_delete`.
The audit details omit filter values, report results and download links.

Logins, refreshes and refresh-token reuse, identity choices, denied access, session
revocations, password changes, reset requests and resets, and every
role, user, invitation, workspace, workspace membership, project, folder, list, page, status category, work item type, priority, estimation scale, cycle, module, work item template, recurring work item, timesheet export, saved report, reporting dashboard, page template, shared saved view, automation rule, relationship kind, label, custom field, workflow, Trash, admission settings and public sharing change are recorded with their outcome. Each event is a log
line with the message `audit` and a row in `audit_events` holding the action (such as `auth.login` or `role.update`), the
outcome and failure code, the actor, session, target, client IP, request
ID and trace ID. Details carry only safe values such as permission names or
changed field names and approved domains, never passwords, tokens or links. Changes of
members and invitations of a workspace, such as `workspace.member_remove` and
`workspace.invitation_accept`, have the workspace as their target. So do those of
projects, folders and lists, such as `project.update` and `folder.move`, whose details name the
project as `project_id`, the others as `folder_id` and `list_id`, of pages, such as `page.share` with a `page_id` and without the title, of refused files of pages as `page.attach`, `page.publish` and `page.withdraw` without the token of the link, a deletion as `deletion_id` and a deleted work item as `item_id`, of refused changes of work items, such as `work_item.update` with an `item_id`, the keys of the `fields` and the `from_status_id` and `to_status_id` of a transition, or with the `item_ids` that were forbidden in a change of several, and of their relationships and parents, such as `work_item.link` with an `other_item_id`, of their files, `work_item.attach` with an `attachment_id` except for a reservation, of their comments, such as `comment.pin` with a `comment_id` and `comment.convert` with a `list_id` as well, of their approval requests, such as `approval.decide` with a `request_id`, and `work_item.change_parent` with a `parent_id`, of their archiving, and of their moves, `work_item.move` with a `list_id` and `item_ids`, of status categories, such as
`status_category.update` with a `category_id`, of triage statuses, such as `triage_status.update` with a `status_id`, of decisions about intake requests, `intake_request.triage` with a `request_id` and the `status`, `intake_request.accept` with the `item_id` and the keys of the custom fields whose answers the reviewer left out as `left_out_fields`, `intake_request.reply` without the text and `intake_request.wake` without an actor for a snooze that is over, of requests without an account, `intake_request.create` and `intake_request.submit` with `anonymous` and without an actor, and only when they succeed, of work item types, priorities and labels, such as
`work_item_type.update` with a `type_id`, of estimation scales, such as `estimation_scale.update` with a `scale_id`, of cycles, such as `cycle.close` with a `cycle_id` and the `destination_id` if there is one, of modules, such as `module.archive` with a `module_id`, and of refused changes of the work items in both, such as `cycle.add_items` with `item_ids`, of templates, such as `work_item_template.update` with a `template_id`, of recurring work items, such as `recurring_work_item.pause` with a `schedule_id`, of exported timesheets, `timesheet.export` with an `export_id`, the `format` and the period, of saved views, such as `saved_view.update` with a `view_id`, `saved_view.publish` and `saved_view.withdraw` without the token of the link, of intake forms, `intake_form.publish` and `intake_form.withdraw` in the same way, of automation rules, such as `automation_rule.exclude` with a `rule_id` and the place, of kinds of relationships, such as `relationship_kind.update` with a `kind_id`, of custom fields, such as `custom_field.update` with a `field_id`, and of workflows, such as `workflow.update` with a `workflow_id` and
`workflow_status.update` with a `status_id` as well. The cleanup
records each deletion that expired as `trash.expire`, without an actor. The workspace is also the target of
`workspace.transfer_ownership`, whose details name both parties as
`previous_owner_id` and `new_owner_id`; a refused one names only the requested
`new_owner_id`. A failed write is
logged and never fails the request. Rows have no foreign keys, so they
outlive the users and roles they name; nothing deletes them, so archive or
prune old rows to suit your retention policy.
