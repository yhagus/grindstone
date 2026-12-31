# grindstone

A Go service on Kratos v3, module `grindstone`. It serves HTTP and stores data in
PostgreSQL through GORM. Redis holds revocations, throttles, cache and jobs.
`README.md` introduces the project. `docs/development.md` covers setup and tests, `docs/api.md` what the
operations do, and `docs/operations.md` every setting and operations.

## Structure

- `api/`: the Protobuf definition of every operation, with its route, request rules and access.
- `internal/biz`: domain types, operations, failures and the repository ports they need, such as
  `biz.RoleRepo`. It imports no other package of this module.
- `internal/data`: `data.Store` implements every repository port and owns the transactions.
- `internal/service`: maps requests to operations and results to replies.
- `internal/server`: transports, middleware, access checks and the mapping of failures to responses.
- `cmd/server`: starts the API and the workers and wires everything by hand. `cmd/migrate` and
  `cmd/seed` hold the database commands, `cmd/storage` prepares and checks the bucket and `cmd/setup` the `.env`.
  `cmd/healthcheck` answers for a running container and `cmd/queue` shows pending work.
- `migrations/`: the numbered Goose SQL files.
- `deploy/compose/dependencies.yaml`: the versions and settings of PostgreSQL, Redis and RustFS. Compose
  files extend it, and tests get an image with `support.Image`.
- `compose.yaml`: development, and the only Compose file at the root.
- `deploy/compose/compose.deploy.yaml`: a deployment, started with `make up`. `docs/installation.md` explains it.
- `tests/`: the feature suites, which drive the built commands from outside.
- `web/`: the web application, a separate package. See "Web application" below.

## Commands

The API runs in the Compose service `app` and the web application in `web`. Tests, checks and generators
run on the host with Go.

- Shared services first: `app` and `web` are the only containers that development needs when the machine
  shares PostgreSQL, Redis and object storage. Before the first start, look at `LOCAL_DEPENDENCIES` in `.env`.
  `0` means they are set up. Without it, run `docker ps`, and when shared ones run, set them up as in
  `docs/development.md`, "Shared services". Let Compose start its own only on a machine that has none.
- Start: `make setup` once, then `docker compose up -d --wait`. An empty database needs `db-migrate` and
  `db-seed` below, and an empty store `docker compose exec app make storage-init`. Keep the containers running
  between tasks. Follow the log with `docker compose logs -f app`.
- Hot reload: a saved source file is live in the running containers within seconds, so check a change there.
  Build an image, with `docker compose up -d --build app` or `web`, only after its Dockerfile changed.
  After a change of `compose.yaml` or of a setting in `.env`, `docker compose up -d` is enough.
- Database: run `docker compose exec app make` with `db-migrate` after adding a migration, `db-seed`,
  `db-status` or `db-rollback`. `db-reset` empties the database and migrates and seeds it again, without
  dropping the database. It deletes all development data, and works in this container only.
- Deployment: `make up`, `make down` and the `make deploy-*` targets act on the deployment only, never on
  development. Mail capture and monitoring in development are the Compose profiles `mail` and `observability`.
- Test: `make test` runs every Go test and needs Docker and, for `tests/browser` and `tests/editor`, the tools of `web/`. One suite: `go test -count=1 ./tests/migration`.
- Fix: `make fmt` and `make imports`.
- Verify: `make check` runs the format, version pin, test integrity, import, vet, lint, vulnerability and
  generated code checks, and `make web-check` for the web application. `make ci` adds the tests,
  the builds and the image. Both download pinned tools on first use and need the tools of `web/`.
  Run `make ci` before pushing, because no pipeline does it for you.

## Conventions

- Use cases: each change of state is a method of a use case, such as `biz.RoleUsecase`, which owns
  the transaction and records the audit event. Services read through the repository port directly.
- Access: every operation declares `(api.policy.v1.access)` in its Protobuf definition. One without
  it is denied to everyone.
- Failures: return a `biz.Failure` for what a client can act on. `internal/server/errors.go` maps it
  to a status, and any other error becomes a 500 whose cause appears only in the log.
- HTTP replies differ from their Protobuf messages: `encodeResponse` in `internal/server/http.go`
  chooses 201, 202 and 204 and unwraps lists. `configs/openapi.yaml` describes the difference and
  `tests/migration/contract_test.go` checks it.
- Generated files are committed: `*.pb.go` and `internal/server/openapi.swagger.json`.
  Change their inputs and run `make generate`.
- Schema: only the explicit database commands change it, never a server start. An applied migration
  stays as it is; a correction is a new one.
- Settings: `configs/config.yaml` holds the defaults and `.env.example` lists every setting. Secrets
  come from the environment or `.env`, and stay out of Git, logs and audit details.
- Mail: record it in the outbox within the transaction of the change that causes it, as
  `biz.AccountUsecase` does. Workers send it.
- Live updates: `internal/data/recording.go` announces each committed write to open views. A table that
  `tableEffects` there does not list makes them read everything again. See `docs/api.md`, "Live updates".
- Tests: every change of behavior needs a feature test through a public entry point, with expected
  values written as literals. See `docs/development.md`, "Reviewing tests".

## Web application

`web/` is a client-rendered Nuxt application with its own dependencies, checks and deployment, which
the Go commands and the `go-implementer` agent leave alone. `web/README.md` covers its setup,
components and hosting. It needs the Node.js and pnpm versions that `web/package.json` pins.
The service `web` has them: put `docker compose exec web sh /app/scripts/web-container.sh` before a
`pnpm` command to run it there.

- Start: `make dev-web`, beside the running API.
  `API_UPSTREAM` points it at an API that is not on localhost:8001.
- Design: read `web/DESIGN.md` before designing or changing any interface: a page, component, layout,
  style or motion. It defines the colors, typography, spacing, component styles and accessibility rules.
  `web/PRODUCT.md` says who the product is for and what it has to do.
- API calls go through the shared client `$api`, inside `unwrap`, as in
  `web/app/composables/useProfile.ts`. Branch on the `errorCode` of an `ApiError`, not its message.
- `web/app/generated` holds types written from the OpenAPI document. After the API changes, run
  `make generate`, then `pnpm check`, which reports the code that no longer matches.
- Credentials: only `$session`, in `web/app/utils/session.ts`, knows the access token. Keep it in
  memory, out of browser storage, URLs and logs. The refresh token stays in the HttpOnly cookie the
  API sets.
- Verify: `make web-check`, then `go test -count=1 ./tests/browser` in the project root. It builds
  the application and runs the specs in `web/tests` in Chromium against the real API. When a tool is
  missing, it prints how to install it. `make web-build` writes the files to deploy.

## Agent skills

### Issue tracker

Track issues and specs in GitHub Issues for `yhagus/grindstone`. See `docs/agents/issue-tracker.md`.

### Triage labels

Use the five default triage labels. See `docs/agents/triage-labels.md`.

### Domain docs

Use a single-context layout with `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
