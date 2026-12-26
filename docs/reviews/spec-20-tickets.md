# Spec 20 ticket review

Published breakdown for [Spec 20](spec-20.md) · [#20](https://github.com/yhagus/grindstone/issues/20) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **20.01 · [#115](https://github.com/yhagus/grindstone/issues/115) — Build immutable candidates and rehearse the operator guide.** Blocked by [#19](https://github.com/yhagus/grindstone/issues/19). An operator identifies both versioned images and follows the documented installation sequence on a clean host.
2. **20.02 · [#116](https://github.com/yhagus/grindstone/issues/116) — Install both deployment shapes and exercise both browser origins.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). An operator starts the exact candidates in isolated environments with local and supplied dependencies and onboards a team.
3. **20.03 · [#117](https://github.com/yhagus/grindstone/issues/117) — Rehearse the complete product journey on the release candidates.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). A team runs the candidate from a fresh workspace through project delivery and reporting using both supported languages.
4. **20.06 · [#137](https://github.com/yhagus/grindstone/issues/137) — Verify concurrent edits, isolation and revocation across the release.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). Two organizations use the same candidates without exposing each other’s data through any client.
5. **20.04 · [#118](https://github.com/yhagus/grindstone/issues/118) — Rehearse upgrade, rollback and matched restoration.** Blocked by [#115](https://github.com/yhagus/grindstone/issues/115). An operator upgrades a disposable installation and demonstrates each rollback path using the recorded candidate digests.
6. **20.05 · [#119](https://github.com/yhagus/grindstone/issues/119) — Record the human release decision.** Blocked by [#116](https://github.com/yhagus/grindstone/issues/116), [#117](https://github.com/yhagus/grindstone/issues/117), [#118](https://github.com/yhagus/grindstone/issues/118), [#137](https://github.com/yhagus/grindstone/issues/137). **Human decision.** The release owner reviews candidate-specific evidence and records a go or hold decision. This review grants no publication or deployment authority.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1 | D1 | 20.01.1 |
| 2, 4 | D2 | 20.01.2 |
| 3, 4, 5 | D2, D3 | 20.02.1 |
| 6 | D3 | 20.02.2 |
| 7, 8 | D4 | 20.03.1 |
| 8, 9 | D4 | 20.03.2 |
| 10, 11 | D4 | 20.06.1 |
| 10, 11 | D4 | 20.06.2 |
| 12, 13 | D5 | 20.04.1 |
| 14, 15 | D6 | 20.04.2 |
| 16 | D4, D7 | 20.05.1 |
| 16 | D7 | 20.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 20.06 · [#137](https://github.com/yhagus/grindstone/issues/137) | New | [#115](https://github.com/yhagus/grindstone/issues/115) | #117 keeps the functional journey. Concurrent edits, isolation and revocation produce separate evidence for #119. |
| [#119](https://github.com/yhagus/grindstone/issues/119) | [#118](https://github.com/yhagus/grindstone/issues/118), [#117](https://github.com/yhagus/grindstone/issues/117), [#116](https://github.com/yhagus/grindstone/issues/116) | [#116](https://github.com/yhagus/grindstone/issues/116), [#117](https://github.com/yhagus/grindstone/issues/117), [#118](https://github.com/yhagus/grindstone/issues/118), [#137](https://github.com/yhagus/grindstone/issues/137) | The release owner must also see isolation and concurrency results for the same candidate. |

## Published issue bodies

### 20.01 · [#115](https://github.com/yhagus/grindstone/issues/115) · Build immutable candidates and rehearse the operator guide

#### Parent

[Spec 20](https://github.com/yhagus/grindstone/issues/20)

#### What to build

An operator identifies both versioned images and follows the documented installation sequence on a clean host.

Stories: 1, 2, 4

Decisions: D1, D2

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Build both images, record exact digests and verify displayed version and release metadata against the candidate. Check that no secret is baked into either image. Pin compatible dependencies, use one revision and reuse the backend image for API and queue.
- [ ] Use the guide from a clean directory. Verify explicit setup, migration and seeding commands, operator prerequisites and the independent secret recovery steps. Keep release publication a separate human decision. Document supported versions, schema compatibility, secret recovery, upgrade and rollback, and check startup alone never changes the schema.

### 20.02 · [#116](https://github.com/yhagus/grindstone/issues/116) · Install both deployment shapes and exercise both browser origins

#### Parent

[Spec 20](https://github.com/yhagus/grindstone/issues/20)

#### What to build

An operator starts the exact candidates in isolated environments with local and supplied dependencies and onboards a team.

Stories: 3, 4, 5, 6

Decisions: D2, D3

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Verify six local containers and three with all dependencies external. Repeat setup without resetting credentials or custom presets, and preserve work through process and container replacement. Keep development fixtures out of production. Verify bootstrap restrictions and onboarding without monitoring, mail, external sign-in or Plane.
- [ ] Use the single origin at port 8000 and separate same-site UI/API subdomains. Verify deep links, session refresh and sign-out flows, socket upgrade and a private browser upload followed by download. Check live updates, generated links and identical file bytes for both origins in both deployment shapes.

### 20.03 · [#117](https://github.com/yhagus/grindstone/issues/117) · Rehearse the complete product journey on the release candidates

#### Parent

[Spec 20](https://github.com/yhagus/grindstone/issues/20)

#### What to build

A team runs the candidate from a fresh workspace through project delivery and reporting using both supported languages.

Stories: 7, 8, 9

Decisions: D4

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Run make ci and check the separately built frontend image from the same revision. Demonstrate a fresh workspace through project setup, nested sharing, item creation, board movement, planning, review, automation, Intake and reporting. Include comments, notifications, time entries and concurrent page recovery. Verify notification, time and closed-cycle results against known records.
- [ ] Repeat key journeys in English and Bahasa Indonesia on desktop and narrow screens using keyboard and touch alternatives. Record candidate digests, commands and observed results.

### 20.06 · [#137](https://github.com/yhagus/grindstone/issues/137) · Verify concurrent edits, isolation and revocation across the release

#### Parent

[Spec 20](https://github.com/yhagus/grindstone/issues/20)

#### What to build

Two organizations use the same candidates without exposing each other’s data through any client.

Stories: 10, 11

Decisions: D4

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Race structured edits and reject a mixed forbidden edit atomically. Interrupt simultaneous page editing and recover all acknowledged work. Revoke access on an open connection and check new requests immediately.
- [ ] Compare two similar workspaces through browser, developer API, search, exports and a local webhook receiver. Refuse fresh signed downloads immediately and confirm an existing link expires within 60 seconds. Record sanitized evidence for each surface.

### 20.04 · [#118](https://github.com/yhagus/grindstone/issues/118) · Rehearse upgrade, rollback and matched restoration

#### Parent

[Spec 20](https://github.com/yhagus/grindstone/issues/20)

#### What to build

An operator upgrades a disposable installation and demonstrates each rollback path using the recorded candidate digests.

Stories: 12, 13, 14, 15

Decisions: D5, D6

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Rehearse a supported upgrade with preserved users, roles, history, attachments and pending work. Verify failure before migration for an incompatible or unverified backup. Drain the queue, use one migration process and verify readiness, login, delivery, retained versions and file bytes after rollout.
- [ ] Simulate an interrupted upgrade, recover the installation and confirm the selected image digests, schema, file contents, retained revisions and single execution of pending work. Document which failures require restoration. Demonstrate compatible image rollback separately from restoring data and objects with independent keys. Record both outcomes without assuming a down migration preserves data.

### 20.05 · [#119](https://github.com/yhagus/grindstone/issues/119) · Record the human release decision

#### Parent

[Spec 20](https://github.com/yhagus/grindstone/issues/20)

#### What to build

The release owner reviews candidate-specific evidence and records a go or hold decision. This review grants no publication or deployment authority.

Stories: 16

Decisions: D4, D7

#### Acceptance criteria

- [ ] Verify the evidence refers to the same candidate and all required stages passed. Link unresolved defects and their owners, and record any limits in the release notes. Compare the operator guide, digests, localization, isolation and recovery results. Reject any evidence from another candidate.
- [ ] A failed critical rehearsal leads to a hold with a retest path. Record the human decision explicitly. Keep historical migration separate and never imply that a deployment has happened without actual evidence.
