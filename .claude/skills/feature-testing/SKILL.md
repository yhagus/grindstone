---
name: feature-testing
description: Writes and runs feature tests through this project's public entry points. Use when adding or changing a scenario in tests/, reproducing a bug, choosing where a test belongs or judging whether an assertion proves anything.
---

# Feature testing

A feature test starts the built application against real containers and observes it from outside, so
it survives any refactoring that keeps the behavior.

## Choose the suite

| Suite | Covers |
| --- | --- |
| `tests/migration` | The API over HTTP, seeding, throttling and the HTTP contract |
| `tests/mail` | Accounts, mailed links, background delivery and the audit trail |
| `tests/schema` | Creating, applying and rolling back migrations |
| `tests/upgrade` | Moving a PostgreSQL 16 database to the pinned version, recovery and the data location |
| `tests/setup` | `make setup`, local mail mode and the first sign-in of a new installation |
| `tests/storage` | `make storage-init` and signed transfers between Chromium and the pinned object storage |
| `tests/deployment` | Both deployment shapes from a clean checkout, their outages, and what development starts |
| `tests/observability` | Logs, traces and metrics |
| `tests/toolchain` | The check that finds files disagreeing about a version |
| `tests/queue` | Replacing the API, worker and Redis containers while work is pending |
| `tests/editor` | The page session and editor extensions of `web/` in Node.js with jsdom, which is no browser, against the built server |
| `web/tests` | The web application in Chromium, which `tests/browser` runs against the built server and a fresh static build |

`tests/support` starts the database, names the image of every other container with `Image`, and gives
access to stored state. Its `State` prepares fixtures
and reads what was stored; the behavior under test always goes through a public entry point.

## Write the scenario

1. Name the regression: a plausible change to the code that this test must turn red.
2. Extend the function that covers the area, such as `testRoles` in `tests/migration/role_test.go`.
   For a new area add `tests/migration/<name>_test.go` and call it from `testAuth` in
   `tests/migration/auth_test.go`, which passes a signed-in administrator's token.
3. Send requests with `apiHTTP`, which checks the status and error code.
4. Cover success, each failure the operation can return, a caller without the permission, and what
   must stay unchanged after a failure.
5. Take expected values from the requirement and write them as literals. A value computed by the code
   under test repeats its mistakes.
6. For a new or changed operation, update the `operations` table in
   `tests/migration/contract_test.go` by hand.

Poll for background work with a deadline, as `tests/mail` does. Use free ports, and let `t.Cleanup` or
the container helpers remove what a test starts.

## Run it

Docker must be running. `make tests-check` rejects assertions that cannot fail, but not an expected
value taken from the wrong place: review those with `docs/development.md`, "Reviewing tests".

```sh
go test -count=1 -run TestDatabase ./tests/migration
make test-feature
make tests-check
```

Done when the test failed without the change for the reason you named, passes with it, and the whole
suite is green.
