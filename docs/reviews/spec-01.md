# Spec 01 — Run the six-container foundation on one host

Approved review copy of [Grindstone #1](https://github.com/yhagus/grindstone/issues/1). See the [ticket breakdown and coverage map](spec-01-tickets.md) for how the stories and decisions will be verified. GitHub tracks implementation progress.

## Problem Statement

An operator wants to install Grindstone on one host, sign in and keep the installation working through restarts and upgrades. Today the development stack exposes the API and frontend on different ports. A successful browser sign-in there does not prove that the packaged frontend routes API and live traffic correctly. The operator also lacks a repeatable way to prepare secrets, preserve queued work across separate processes and verify private file transfers before storing real data.

## Solution

Give the operator a repeatable installation with one browser address, explicit database commands and three application containers. Include PostgreSQL, Redis and RustFS locally or let the operator supply them. Prove the setup with a real Administrator sign-in, a recoverable queued operation, a private file round trip and a restart that preserves data.

## User Stories

1. As a contributor, I want a clean build to use the same pinned tools on the host and in containers, so that I can reproduce a release candidate.
2. As a contributor, I want isolated tests to exercise the target database and cache versions, so that a passing test reflects the deployed system.
3. As an operator, I want setup to fill missing secrets and validate configuration, so that I can start without inventing credentials or exposing them in output.
4. As an operator, I want setup to preserve existing keys and settings, so that a second run cannot strand pending work.
5. As an Administrator, I want to sign in locally without an SMTP server, so that a new installation can be initialized independently.
6. As an operator using mail verification, I want mail failures to stay visible, so that an outage cannot silently weaken sign-in rules.
7. As an operator, I want a tested upgrade from PostgreSQL 16 to 18.7 on a disposable copy, so that I know how to validate the data and recover before changing a live installation.
8. As an operator, I want database records to survive container replacement, so that maintenance preserves accounts and pending events.
9. As an operator, I want the API and queue/scheduler to run independently from one backend image, so that I can restart one without running background jobs twice.
10. As a user, I want a committed background action to survive downtime, so that a queued operation can finish after recovery.
11. As a user, I want failed changes and retried events to leave no spurious or duplicate business effects, so that I can trust the result.
12. As an operator, I want Redis to retain queued work through replacement and protect it from cache eviction, so that temporary data cannot displace pending jobs.
13. As a user, I want to open the frontend at localhost:8000, sign in, reload my dashboard and sign out, so that my session works through one address.
14. As an operator, I want the same sign-in flow on same-site frontend and API subdomains, so that I can keep my existing proxy arrangement.
15. As a contributor, I want a failed API request to return an API error and a WebSocket request to reach its intended upstream, so that routing failures surface before live features ship.
16. As an operator, I want the browser to upload and retrieve a private object with temporary access, so that I can validate storage routing without exposing permanent credentials.
17. As an operator, I want an object to survive storage container replacement and remain inaccessible anonymously, so that maintenance preserves both content and privacy.
18. As an operator, I want a clean installation to run six containers locally or three with external backing services, so that I can choose how to host it.
19. As an Administrator, I want migrations and seeding to be explicit and repeatable, so that a restart cannot change the schema, reset my credentials or admit users before initialization.
20. As an operator, I want health checks and orderly shutdown to distinguish downtime from process failure, so that I can diagnose and recover an interrupted deployment.
21. As a contributor, I want local hot reload, mail capture and optional monitoring, so that I can diagnose failures without adding production dependencies.

## Implementation Decisions

- **D1. Reproducible build.** Align Go, Kratos, Nuxt, Node, pnpm, image and lockfile pins. Generate the existing Protobuf, OpenAPI and frontend contracts reproducibly. Use PostgreSQL 18.7 for development, deployment and disposable test services. Retain PostgreSQL 16 only for the upgrade rehearsal.
- **D2. Repeatable setup.** Add the missing setup command and complete the example configuration. Preserve operator settings, generate independent missing secrets and reject unsafe production defaults with redacted diagnostics. Share a stable outbox key between the two Go processes.
- **D3. Explicit mail mode.** Add an explicit local configuration that starts without SMTP and allows the verified seed Administrator to sign in. Preserve verification in mail-enabled mode even during an outage.
- **D4. Database continuity.** Give PostgreSQL a configurable persistent data location. Provide an explicit, verified upgrade and recovery path using a disposable copy. Keep the source intact.
- **D5. Process separation.** Reuse the existing API-only and background-process arguments in the same backend image. The latter handles both scheduling and consumption. Give Redis persistent storage and protect queue data from cache eviction.
- **D6. Durable handoff.** Extend the transactional mail outbox to critical events, recording them with the business change. Bound retries and make each consumer tolerate duplicate delivery. Verify the effect through an observable operation.
- **D7. Browser routing.** Route API and WebSocket requests before the frontend fallback. Preserve existing API paths, align the UI origin, session cookies and mail links, and support same-site split hosts. Add a WebSocket echo fixture available only to isolated tests.
- **D8. Storage boundary.** Add RustFS, private bucket initialization, persistent storage and distinct server and browser endpoint configuration. Add an isolated signed transfer fixture. Keep storage credentials server-side and limit signed downloads to 60 seconds.
- **D9. Installation.** Add the missing start command and distinct Compose environments. Support three applications with either three local dependencies or operator-supplied endpoints. Preserve development hot reload and optional tools. Use explicit migration and seed commands and block registration until initialization succeeds.
- **D10. Health and recovery.** Exercise the existing liveness and readiness endpoints, add visibility into the queue process and verify graceful shutdown. Document installation, recovery and expected service counts.

## Testing Decisions

Use a disposable installation as the primary test boundary. Exercise the public commands and browser experience against built services. Assert literal outcomes, including the number of running services, which credentials still work, whether a message arrives and which bytes a browser retrieves. Keep private operator data and real installations out of the tests.

| Area | Existing precedent | Evidence to add |
| --- | --- | --- |
| Build, migration, configuration and seed | The migration lifecycle and database feature suites run the actual commands, repeat migrations and exercise the seeded administrator. | Clean build, repeated setup, a PostgreSQL 16 fixture upgraded to 18.7, preserved records, and an explicit recovery rehearsal. |
| Browser and proxy | The existing Chromium session suites exercise the built frontend and API, refresh and sign-out. | Repeat the journey through the packaged frontend and split hosts. Exercise an unknown API path, an unrelated origin and the test-only WebSocket echo. |
| Queue and outbox | The mail feature suite starts separate API and queue processes and tests rollback, repeated handoffs and recovery after a crash. | Replace both processes while a committed delivery is pending. Check one effect for the replayed event, zero for a rolled-back operation and continued readability with the preserved key. |
| Storage | Extend the existing isolated browser harness with a signed RustFS transfer fixture. | Compare uploaded and downloaded bytes, reject anonymous and expired reads and repeat the read with a new authorization after replacement. |
| Packaged deployment | Existing database health tests exercise dependency loss and recovery. | Rehearse both deployment shapes, distinguish liveness from readiness and verify graceful shutdown. Confirm no test-only endpoint is exposed in production. |

## Out of Scope

Staff invitation redemption and dashboard switching belong to Spec 02. Theme and localization controls belong to Spec 05. Product attachments, quotas and Trash belong to Spec 10. Live page editing belongs to Spec 13. Scheduled backups, the full operator dashboard and the final release rehearsal belong to Specs 19–20. The Plane migration has its own future scope.

## Further Notes

The local and external deployment shapes share the same application images. Use the existing seeded profile dashboard for the sign-in check. The first specification can close when the operator can reproduce the complete journey and inspect the results of the failure cases. See ADRs 0002, 0003, 0017, 0018 and 0020.
