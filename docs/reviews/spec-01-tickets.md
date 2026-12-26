# Spec 01 ticket review

Approved breakdown for [Spec 01](spec-01.md), published under [GitHub #1](https://github.com/yhagus/grindstone/issues/1). The seven tickets below cover 21 user stories and 10 implementation decisions. GitHub tracks implementation progress.

## Approved breakdown

1. **[#21](https://github.com/yhagus/grindstone/issues/21) — Build and sign in on the target toolchain.** No blocker. A contributor can build both images from clean inputs and exercise the seeded application on disposable target services.
2. **[#22](https://github.com/yhagus/grindstone/issues/22) — Repeat setup and sign in without SMTP.** No blocker. An operator can run setup twice and use the same verified account and secrets. The current stack already exposes migration, seed and login.
3. **[#23](https://github.com/yhagus/grindstone/issues/23) — Upgrade and recover the database.** Blocked by #21. An operator can migrate a disposable PostgreSQL 16 installation and verify its records on 18.7.
4. **[#24](https://github.com/yhagus/grindstone/issues/24) — Deliver pending work after API and queue restarts.** Blocked by #21 and #22. The target Redis environment and stable shared key enable recovery. The database upgrade rehearsal can run independently.
5. **[#25](https://github.com/yhagus/grindstone/issues/25) — Use the application through either browser origin.** No blocker. The existing sign-in journey can go through the proxy with explicit test settings, independently of the new setup command.
6. **[#120](https://github.com/yhagus/grindstone/issues/120) — Verify a private RustFS transfer in a browser.** Split from #23 and blocked by #22 for safe credential provisioning. Demonstrate a private upload, expiry and recovery using an isolated fixture, independently of the database upgrade and product attachment UI.
7. **[#26](https://github.com/yhagus/grindstone/issues/26) — Install and recover both deployment shapes.** Blocked by #23, #24, #25 and #120. Operators get the complete startup command, topology selection, initialization checks and recovery guide.

## Coverage map

**Gaps resolved.** Every story and implementation decision has an acceptance check. The review separated the RustFS transfer from the PostgreSQL upgrade, moved Redis durability into the queue recovery ticket and made the initial sign-in and failure checks explicit.

The table maps every story and implementation decision to an acceptance criterion below. Numbers after the period in the right column count checkboxes within that ticket, starting at one. Each story and decision has a primary owner. The final installation rehearsal checks the integrated outcome.

| Stories | Decisions | Acceptance criteria |
| --- | --- | --- |
| 1, 2 | D1 | #21.1–2 |
| 3, 4 | D2 | #22.1–2 |
| 5, 6 | D3 | #22.3–4 |
| 7, 8 | D4 | #23.1–3 |
| 9, 12 | D5 | #24.1–2 |
| 10, 11 | D6 | #24.3–4 |
| 13, 14, 15 | D7 | #25.1–4 |
| 16, 17 | D8 | #120.1–3 |
| 18, 19, 21 | D9 | #26.1–3 |
| 20 | D10 | #26.4–5 |

The storage and socket checks use test fixtures only. Product features listed under Out of Scope have no implementation tickets here.

## Blocker changes

| Ticket | Previous blockers | Approved blockers |
| --- | --- | --- |
| #21 | None | None |
| #22 | #21 | None |
| #23 | #21 | #21 |
| #24 | #22, #23 | #21, #22 |
| #25 | #22 | None |
| #120 | New | #22 |
| #26 | #24, #25 | #23, #24, #25, #120 |

GitHub records the parent and blockers as native relationships. All seven tickets carry the `ready-for-agent` label. Tickets #21, #22 and #25 can start independently.

## Approved issue bodies

### 01.01 · #21 · Build and sign in on the target toolchain

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

A contributor can start from a clean checkout, build the frontend and backend using the recorded tool versions, initialize disposable services and sign in with the seeded Administrator. Reuse the existing browser and migration suites.

Stories: 1–2

#### Acceptance criteria

- [ ] Align Go, Kratos, Nuxt, Node and pnpm pins, lockfiles and image builds. A clean build produces both images. Repeating contract generation leaves the generated outputs unchanged. Document how to detect stale tooling.
- [ ] Run the Go feature and Chromium sign-in journeys on disposable PostgreSQL 18.7, the selected stable Redis version and mail capture. Record the compatible RustFS pin for the storage fixture. No test touches operator data.

### 01.02 · #22 · Repeat setup and sign in without SMTP

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

An operator can prepare the installation from the environment example, run the existing migration and seed commands and sign in locally without supplying a mail server.

Stories: 3–6

#### Acceptance criteria

- [ ] The new setup command fills missing secrets independently, including a stable outbox key and storage credentials. Two runs preserve operator overrides, credentials and keys.
- [ ] Invalid production settings fail with actionable diagnostics. Secrets stay out of tracked configuration, console output, logs and audit details.
- [ ] With local mode explicitly enabled and no SMTP endpoint, the seeded Administrator can sign in through the existing login screen. The installation stays closed to registration before initialization.
- [ ] A broken mail-enabled configuration fails validation or reports delivery failure visibly. An unverified registrant still cannot sign in during an outage.

### 01.03 · #23 · Upgrade and recover the database

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

An operator can take a disposable copy of a PostgreSQL 16 installation through the documented upgrade, confirm previously saved data and recover from a failed attempt.

Stories: 7–8

#### Acceptance criteria

- [ ] Back up a PostgreSQL 16 fixture with an existing account and pending event. Restore or upgrade to 18.7 and verify the original login, stable identifiers, migration status and pending record.
- [ ] Recreate the database container at a configured persistent location. The same account and pending record remain available. A server restart leaves the schema unchanged.
- [ ] Rehearse a failed upgrade on a copy, retain the source and prove recovery with the same fixture. Record the actual steps and outcomes without credentials.

### 01.04 · #24 · Deliver pending work after API and queue restarts

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

A user can rely on a committed operation finishing when the queue returns. An operator can run both Go roles separately, replace the containers and observe recovery using mail capture and a test event consumer.

Stories: 9–12

#### Acceptance criteria

- [ ] Start the API alone and commit a delivery. It stays pending until the queue/scheduler starts from the same backend image. Only that process consumes work.
- [ ] Configure Redis persistence and protect queued work from ordinary cache eviction. A known queued task survives Redis container replacement and can run.
- [ ] Replace the API and queue while delivery is pending. The preserved key allows the original encrypted mail to reach mail capture. Exercise a critical non-mail event with the same transactional handoff.
- [ ] Roll back the initiating transaction and observe zero effects. Retry a committed event, including after a controlled interruption, and observe one business effect. Show bounded retries and graceful shutdown.

### 01.05 · #25 · Use the application through either browser origin

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

An Administrator can use the same sign-in and sign-out journey through one local address or same-site frontend and API subdomains. Keep development reload available and verify live traffic forwarding with a test-only upstream.

Stories: 13–15

#### Acceptance criteria

- [ ] Through the frontend at localhost:8000, sign in, reload the protected dashboard, renew the session and sign out. Reopening the protected page requires sign-in.
- [ ] Repeat through same-site subdomains. Generated mail links use the configured frontend address. An unrelated origin cannot make credentialed calls. Logs omit sensitive query values.
- [ ] A deep link returns the app shell, while an unknown API path returns an API error. Forward the original API path without losing or duplicating its prefix.
- [ ] In a disposable environment, a browser exchanges a known message with a WebSocket echo fixture through the proxy. The production image exposes no echo endpoint.

### 01.07 · #120 · Verify a private RustFS transfer in a browser

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

An operator can prove that private object storage works from both the server network and the browser. Use an isolated signed transfer fixture with the storage configuration prepared at setup.

Stories: 16–17

#### Acceptance criteria

- [ ] Initialize a private bucket with configurable storage and separate internal and public addresses. The browser uploads and downloads a known object through signed URLs and receives identical bytes.
- [ ] Anonymous reads and expired links fail. A signed download expires within 60 seconds of issue. Permanent storage credentials stay server-side. The fixture is absent in production.
- [ ] Recreate the storage container, request a fresh signed URL and read the same bytes. Document the endpoint and persistence checks for a local or operator-supplied store.

### 01.06 · #26 · Install and recover both deployment shapes

#### Parent

[Spec 01](https://github.com/yhagus/grindstone/issues/1)

#### What to build

An operator can choose local or supplied backing services, start a clean deployment and diagnose it after a failure. Provide the new start command, explicit upgrade-safe installation steps and a repeatable deployment rehearsal.

Stories: 18–21

#### Acceptance criteria

- [ ] Setup and startup leave exactly six base containers with local dependencies and three application containers with externally supplied endpoints. Verify the frontend, API and queue roles in each shape.
- [ ] Run migration and seed explicitly, then sign in on port 8000. Confirm that registration stayed closed before initialization. Rerun setup and seed, replace the application containers and sign in with the original account. Startup alone never migrates or seeds.
- [ ] Verify development hot reload, optional mail capture and monitoring, and isolated test data. The base deployment starts without the optional tools.
- [ ] Interrupt a database or Redis connection. Readiness reports unavailable while liveness continues to succeed. Restore connectivity and verify readiness and the browser session recover.
- [ ] Stop and restart the queue process during a controlled delivery. The operator can distinguish a stopped consumer from an idle one and confirm graceful drain or safe retry. Record the installation and recovery procedure.
