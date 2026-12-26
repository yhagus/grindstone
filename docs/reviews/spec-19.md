# Spec 19 — Operate, back up and restore the installation

Review copy of [Grindstone #19](https://github.com/yhagus/grindstone/issues/19). GitHub tracks implementation progress.

## Problem Statement

An operator needs to diagnose a stalled queue or full store without reading project content. A backup is useful only if the operator can recover records, files, revisions and pending work together on a clean host.

## Solution

Complete the Administrator controls for policy, jobs, storage and health. Provide encrypted backups and explicit restoration with a rehearsal that proves a recovered installation works.

## User Stories

1. As an Administrator, I want to change product policy without restarting services, so that I can respond to operational needs.
2. As an operator, I want deployment secrets and addresses outside editable policy, so that dashboard changes cannot expose infrastructure credentials.
3. As an Administrator, I want invalid changes and lockout prevented, so that the installation stays manageable.
4. As an Administrator, I want a version and health overview without optional monitoring, so that I can diagnose a basic deployment.
5. As an operator, I want to distinguish an idle queue from a failed consumer, so that I know when delivery needs intervention.
6. As an Administrator, I want job counts, durations, attempts and safe errors, so that I can identify failed work.
7. As an Administrator, I want to retry an eligible failure or cancel pending work, so that I can intervene without duplicating effects.
8. As an Administrator, I want to see usage by workspace and project without opening files, so that I can allocate capacity privately.
9. As an Administrator, I want to adjust types, limits and quotas, so that new uploads follow installation policy.
10. As an Administrator, I want to inspect cleanup and failed transfers, so that I can reclaim space without losing retained files.
11. As an operator, I want to correlate a request with its job, so that I can trace an interruption safely.
12. As an operator, I want to create, list and verify matched backups, so that I can select a complete recovery point.
13. As an operator, I want scheduled encrypted copies with off-host retention, so that a failed host cannot destroy the only copy.
14. As an operator, I want keys recoverable separately, so that a backup alone contains no deployment secrets.
15. As an operator, I want an incompatible or corrupt restore stopped before replacement, so that existing data remains intact.
16. As an operator, I want to restore into an isolated installation, so that I can prove the backup works before relying on it.
17. As a returning member, I want retained versions and private attachments restored under current access, so that recovery preserves my work and privacy.
18. As an operator, I want pending events and sessions reconciled before reopening, so that completed work stays complete and stale sessions cannot regain access.

## Implementation Decisions

- **D1. Runtime policy.** Complete protected Administrator settings for registration, authentication, email policy, notifications, workspace defaults, retention and sharing. Propagate validated changes to API and queue without restarting. Preserve the last Administrator, previous values on failure and redacted audit history. Keep ports, infrastructure endpoints, credentials and keys in deployment configuration.
- **D2. Job controls.** Add Background Jobs summaries, scheduled, pending, processing, completed, failed and retry history with time, duration and redacted outcomes. Allow eligible retry and pending cancellation only. Resolve races against actual state and preserve prior attempts.
- **D3. Storage.** Add Storage health, usage, allowed types, limits, quotas, reservations, abandoned transfers and cleanup controls. Apply changes to new reservations. Preserve retained and restorable objects while removing eligible orphans and expired exports. Installation visibility confers no read access to private content.
- **D4. Health.** Extend Overview and add System Health with running version, dependency health, consumer activity and usage. Retain distinct liveness and readiness and structured request and job identifiers. Keep OpenTelemetry, Prometheus, Grafana and Jaeger optional. Add protected audit history access without exposing sensitive inputs.
- **D5. Backup commands.** Add the operator commands `grindstone backup create`, `grindstone backup list` and `grindstone backup verify`. Capture a consistent PostgreSQL and RustFS point, recoverable non-secret settings, application and schema versions and a checksum manifest. Encrypt backups and configure staging, scheduling, independent off-host copies and retention. Protect a known good copy if transfer fails. Document separate recovery of encryption and outbox keys.
- **D6. Restore.** Add `grindstone backup restore` with manifest, key and compatibility checks and safeguards for existing data. Recover matched data, settings and objects, reconcile pending events and session state and verify the result before opening writes. Record elapsed time, recovery point, operator steps and rollback options.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend browser, audit and observability tests. Apply a live setting, reject invalid and Staff edits, and protect the last Administrator. Boot without monitoring, lose a dependency, inspect readiness and recover. Enable optional monitoring separately and trace one job without exposing content.
- Extend outbox restart tests. Retry a failed job twice and observe one business effect. Cancel a pending job and expect zero effects. Race completion and cancellation. Change a quota and repeat cleanup with failed, expired and restorable files. Inspect usage without opening private objects.
- Use the migration command harness on isolated storage. Schedule, list, verify and prune encrypted copies. Interrupt off-host transfer. Reject missing, corrupt and incompatible parts and a missing key before replacing data.
- Restore to a clean host with separately recovered keys. Sign in, inspect a named page revision, compare attachment bytes and closed cycle results and check denied access. Resume one pending event once and observe no replay of completed work.

## Out of Scope

Release sign-off and upgrade rehearsals are in 20. Neither editing deployment secrets in the dashboard nor operating on live customer data is part of the rehearsal.

## Further Notes

Requires Spec 18. Build on the persistence, basic health and manual recovery paths of 01. See ADRs 0002, 0003, 0018 and 0020.

Record the commands, observed results and remaining limitations on this issue before closure.
