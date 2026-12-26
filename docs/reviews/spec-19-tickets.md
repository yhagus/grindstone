# Spec 19 ticket review

Published breakdown for [Spec 19](spec-19.md) · [#19](https://github.com/yhagus/grindstone/issues/19) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **19.01 · [#109](https://github.com/yhagus/grindstone/issues/109) — Change live installation policy without exposing secrets.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An Administrator changes registration, authentication, email policy, notifications, workspace defaults, retention and public sharing in protected settings.
2. **19.02 · [#110](https://github.com/yhagus/grindstone/issues/110) — Inspect, retry and cancel background work.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An Administrator distinguishes pending, scheduled, processing, completed, failed and retried jobs and intervenes only where permitted.
3. **19.03 · [#111](https://github.com/yhagus/grindstone/issues/111) — Manage storage capacity without reading private files.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An Administrator inspects storage health and usage by project and workspace, adjusts upload policy and tracks cleanup.
4. **19.04 · [#112](https://github.com/yhagus/grindstone/issues/112) — Diagnose service health with or without monitoring.** Blocked by [#110](https://github.com/yhagus/grindstone/issues/110), [#111](https://github.com/yhagus/grindstone/issues/111). An Administrator checks version, consumer activity, dependency status, storage usage and protected audit history from Overview and System Health.
5. **19.05 · [#113](https://github.com/yhagus/grindstone/issues/113) — Create and verify one matched encrypted backup.** Blocked by [#18](https://github.com/yhagus/grindstone/issues/18). An operator creates a consistent recovery point, lists it and verifies its contents with independently held keys.
6. **19.07 · [#136](https://github.com/yhagus/grindstone/issues/136) — Schedule encrypted off-host copies and prune safely.** Blocked by [#113](https://github.com/yhagus/grindstone/issues/113). An operator sets retention and a schedule and can recover a verified copy away from the source host.
7. **19.06 · [#114](https://github.com/yhagus/grindstone/issues/114) — Restore matched data and reconcile pending work.** Blocked by [#113](https://github.com/yhagus/grindstone/issues/113). An operator restores to a clean installation, checks real records and reconciles sessions and pending events before reopening writes.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 3 | D1 | 19.01.1 |
| 2, 3 | D1 | 19.01.2 |
| 6, 7 | D2 | 19.02.1 |
| 6, 7 | D2 | 19.02.2 |
| 8, 9 | D3 | 19.03.1 |
| 10 | D3 | 19.03.2 |
| 4, 5 | D4 | 19.04.1 |
| 2, 11 | D4 | 19.04.2 |
| 12, 14 | D5 | 19.05.1 |
| 14, 15 | D5 | 19.05.2 |
| 13 | D5 | 19.07.1 |
| 13, 14 | D5 | 19.07.2 |
| 15, 16 | D6 | 19.06.1 |
| 16, 17 | D6 | 19.06.2 |
| 18 | D6 | 19.06.3 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 19.07 · [#136](https://github.com/yhagus/grindstone/issues/136) | New | [#113](https://github.com/yhagus/grindstone/issues/113) | #113 proves a matched backup. Off-host scheduling and pruning can proceed in parallel with restore. |

## Published issue bodies

### 19.01 · [#109](https://github.com/yhagus/grindstone/issues/109) · Change live installation policy without exposing secrets

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An Administrator changes registration, authentication, email policy, notifications, workspace defaults, retention and public sharing in protected settings.

Stories: 1, 2, 3

Decisions: D1

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Apply an authorized product setting and observe the change without restarting either Go process. Projects continue working without external sign-in or notification providers. Invalid configuration leaves the previous setting intact. Check the observable result of each policy group, including safe audit outcomes and propagation to queued work.
- [ ] A Staff session cannot use the controls. The last Administrator cannot be locked out through a policy edit. No configuration page, export or audit event discloses an infrastructure secret. Keep infrastructure endpoints, ports, credentials and encryption keys in deployment settings only.

### 19.02 · [#110](https://github.com/yhagus/grindstone/issues/110) · Inspect, retry and cancel background work

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An Administrator distinguishes pending, scheduled, processing, completed, failed and retried jobs and intervenes only where permitted.

Stories: 6, 7

Decisions: D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Reproduce a failed fixture, inspect it and retry through the dashboard. Observe one business effect and a retained attempt history. Cancelling a pending job prevents execution. Verify counts, dates, durations, attempt results and cancellation through the real queue.
- [ ] Reject duplicate retries, invalid state transitions and unauthorized actions. A job racing with cancellation cannot be silently marked cancelled after completion. No private content appears in diagnostics. Check denial leaves the prior state visible without exposing payloads.

### 19.03 · [#111](https://github.com/yhagus/grindstone/issues/111) · Manage storage capacity without reading private files

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An Administrator inspects storage health and usage by project and workspace, adjusts upload policy and tracks cleanup.

Stories: 8, 9, 10

Decisions: D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] An installation Administrator can see byte counts and connectivity without reading a private object. Edited quotas apply to new reservations. An over-quota upload fails without consuming extra allowance. Apply allowed types and size limits on the next reservation and verify no private file link is available.
- [ ] Run cleanup with one failed, one expired and one restorable attachment. Repeat it safely and verify totals. Failed storage connectivity produces an actionable status. Inspect abandoned reservations and expired exports before and after cleanup.

### 19.04 · [#112](https://github.com/yhagus/grindstone/issues/112) · Diagnose service health with or without monitoring

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An Administrator checks version, consumer activity, dependency status, storage usage and protected audit history from Overview and System Health.

Stories: 2, 4, 5, 11

Decisions: D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Boot with no monitoring services and inspect status. Lose a dependency, observe readiness and recovery, and confirm the Administrator can distinguish an idle queue from a failed consumer. Verify liveness remains available during readiness failure. Check the displayed version and restored base health.
- [ ] Enable the observability profile on an isolated deployment. Correlate a request with its background job using safe identifiers. Inspect logs, metrics and audit export for unintended content or secrets. Check correlated request and job identifiers without private bodies. Verify a Staff user cannot read protected audit history.

### 19.05 · [#113](https://github.com/yhagus/grindstone/issues/113) · Create and verify one matched encrypted backup

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An operator creates a consistent recovery point, lists it and verifies its contents with independently held keys.

Stories: 12, 14, 15

Decisions: D5

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Create a backup with active data, historical page versions and retained objects. List it and verify integrity. Missing, corrupt or incompatible parts fail clearly before restoration. Include matched PostgreSQL and RustFS, non-secret settings, application and schema versions and an integrity manifest. Record the recovery point under active writes.
- [ ] Verify encryption and configurable staging. Document independent recovery of backup and outbox keys. Confirm deployment secrets are absent from the captured configuration.

### 19.07 · [#136](https://github.com/yhagus/grindstone/issues/136) · Schedule encrypted off-host copies and prune safely

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An operator sets retention and a schedule and can recover a verified copy away from the source host.

Stories: 13, 14

Decisions: D5

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Run scheduled creation and transfer on disposable data. Verify the remote copy independently and check pruning on both sides of a configured retention cutoff.
- [ ] Interrupt the transfer, retain the last known good copy and retry. Verify the recovery keys remain separate from backup storage.

### 19.06 · [#114](https://github.com/yhagus/grindstone/issues/114) · Restore matched data and reconcile pending work

#### Parent

[Spec 19](https://github.com/yhagus/grindstone/issues/19)

#### What to build

An operator restores to a clean installation, checks real records and reconciles sessions and pending events before reopening writes.

Stories: 15, 16, 17, 18

Decisions: D6

Record commands, observed outcomes and recovery evidence on isolated data. Omit secrets and private payloads.

#### Acceptance criteria

- [ ] Reject incompatible inputs, corruption, missing objects or keys before replacing any data. Protect nonempty targets and inspect restored configuration and versions.
- [ ] With independently recovered secrets, sign in, read a named page revision, retrieve a retained file and compare checksums. Verify private access and cycle results with known users. Check access for a restricted viewer and reconcile session revocations.
- [ ] An invalid manifest or missing key fails safely. Resume a pending job once without duplicating a completed effect. Record observed restore time, recovery point, operator steps and rollback options. Confirm previously completed effects stay complete.
