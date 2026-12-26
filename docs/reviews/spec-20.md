# Spec 20 — Rehearse, verify and release Grindstone v1

Review copy of [Grindstone #20](https://github.com/yhagus/grindstone/issues/20). GitHub tracks implementation progress.

## Problem Statement

An operator needs evidence that the exact release can start on a clean host, preserve an existing installation and recover from an interrupted upgrade. A successful development build leaves those questions open.

## Solution

Prepare immutable candidates and an operator guide. Rehearse installation, daily use, isolation, upgrade, rollback and restoration with those same candidates. Present the evidence to the release owner for a decision.

## User Stories

1. As a release engineer, I want versioned frontend and backend images from one revision, so that I can identify precisely what was tested.
2. As an operator, I want a guide with prerequisites, supported versions and recovery steps, so that I can reproduce the installation independently.
3. As an operator, I want to start with local or supplied dependencies, so that I can choose the appropriate footprint.
4. As an operator, I want to repeat setup without changing secrets or customizations, so that routine maintenance preserves the installation.
5. As an Administrator, I want to sign in and onboard Staff without external services, so that an isolated team can begin work.
6. As a user, I want deep links, sessions, live updates and file transfers through either routing mode, so that deployment choices preserve the same experience.
7. As a member, I want to complete a project journey from setup through reporting, so that I can use v1 with fresh data.
8. As a multilingual team, I want English and Bahasa Indonesia verified across devices, so that we can work together on desktop and mobile browsers.
9. As a keyboard user, I want alternatives to pointer-only operations, so that I can complete essential work.
10. As a project lead, I want proof that conflicting edits and revoked access are handled correctly, so that concurrent work preserves the intended result.
11. As a workspace manager, I want isolation checked across browser, API, exports, search and webhooks, so that one organization cannot see another’s work.
12. As an operator, I want incompatible images, schema or backups detected early, so that I can stop before a damaging upgrade.
13. As an operator, I want a rehearsed upgrade preserving users, grants and records, so that I can update with confidence.
14. As an operator, I want to know when rollback needs matched restoration, so that I can choose a safe recovery path.
15. As an operator, I want pending work resumed once after an interrupted rollout, so that recovery does not duplicate business effects.
16. As a release owner, I want candidate-specific evidence, risks and retest instructions, so that I can record a defensible go or hold decision.

## Implementation Decisions

- **D1. Candidate identity.** Pin compatible dependencies and build immutable semantically versioned frontend and backend images from one revision. Record digests and compare with running metadata. Use one backend image for API and queue/scheduler with separate arguments. Check images for embedded secrets.
- **D2. Operator guide.** Document prerequisites, environments, supported versions and schema compatibility, storage and separately recovered secrets. From a clean directory rehearse the Spec 01 operator sequence of `make setup`, `make up`, `make db-migrate` and `make db-seed`. Verify no automatic schema changes, premature registration or resets of settings and presets.
- **D3. Topologies.** Run six local containers and three application containers with all dependencies supplied externally. Use persistent isolated storage, production settings and no development fixtures. Exercise port 8000 single-origin and same-site split hosts without mandatory mail, monitoring, external sign-in or Plane.
- **D4. Verification.** Run `make ci`, build the frontend image separately with `make web-image` and check the packaged frontend. Tie results to the same revision and run packaged journeys against recorded digests. Keep reproducible commands, sanitized evidence, expected and observed outcomes, environment details and limitations.
- **D5. Upgrade.** Check compatibility and a verified recoverable backup before migration. Drain work, use one explicit migration process and verify readiness, sign-in, delivery, files and retained data. Record the supported source and destination versions.
- **D6. Recovery.** Rehearse rollback to compatible images and a separate interrupted upgrade requiring matched database and object restoration with independent keys. Document the decision between them. Never rely on a down migration to preserve data.
- **D7. Decision.** Assemble release notes, the guide and evidence for the exact candidates. Link defects, owners, residual risks and retest steps. A critical failure requires a hold. Require the release owner to record the decision explicitly and keep publication separate.

## Testing Decisions

Run the packaged release in disposable environments. Compare public results with literal expectations using synthetic data. Exercise browser journeys in Chromium against the real API in English and Bahasa Indonesia.

- Extend the migration lifecycle, database health and session journeys. Count six or three containers, repeat setup, replace containers and check preserved credentials, data and presets. For both routing modes reload a deep link, refresh, sign out, connect a live client and compare private upload and download bytes.
- On fresh data onboard Staff, share one nested folder, create and move an item on a board, plan a cycle, discuss and notify, co-edit and recover a page, approve a change, run an automation, accept Intake, record time and inspect reports. Repeat key actions at phone width and by keyboard.
- Use two workspaces with similar names. Check search, exports, API, webhooks and browser results. Race edits, reject a mixed unauthorized change, revoke on an open connection and verify no new signed link and expiry of the prior link within 60 seconds.
- Extend outbox and restore rehearsals. Stop an incompatible upgrade before migration. Verify a successful upgrade, both recovery paths, exact versions, schema, users, roles, history, file bytes, retained page versions and one execution of pending work. Reject evidence from a different candidate.

## Out of Scope

The readiness review does not authorize release publication, deployment to an operator’s host or Plane data migration. Billing, native apps, incoming email, native provider connectors, marketplaces and plugins remain outside v1.

## Further Notes

Requires Spec 19. Keep the human release decision distinct from automated verification. See ADRs 0001, 0002, 0017 and 0020.

Record the commands, observed results and remaining limitations on this issue before closure.
