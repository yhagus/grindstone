# Spec 10 — Store private attachments in RustFS and manage their lifecycle

Review copy of [Grindstone #10](https://github.com/yhagus/grindstone/issues/10). GitHub tracks implementation progress.

## Problem Statement

A team needs to attach private files to work without giving the browser permanent storage credentials. A failed upload, a move or a deleted folder can otherwise waste space, expose a file or make restoration impossible.

## Solution

Let authorized users transfer files directly to private RustFS storage, confirm each upload and retrieve files under the owning record’s current permissions. Keep recoverable files and reclaim abandoned space.

## User Stories

1. As a contributor, I want to attach a file to an accessible work item, so that my team can review supporting material.
2. As a contributor, I want file type, size and quota feedback before upload, so that I can choose an acceptable file.
3. As a contributor, I want progress, cancellation and retry, so that a network interruption does not force duplicate attachments.
4. As a reviewer, I want only completed files shown, so that I never download a partial upload.
5. As a member, I want to see who attached a file and when, so that I can trace changes.
6. As a reader, I want to retrieve the exact bytes I was given, so that I can rely on the attachment.
7. As a folder manager, I want new downloads refused immediately after revocation, so that old permissions cannot create new links.
8. As a reader, I want an active transfer allowed to finish, so that a link expiring mid-transfer does not interrupt it.
9. As a project lead, I want files to follow an item’s new permissions after a move, so that access follows the current project.
10. As a member, I want files retained through Archive and Trash, so that restoring a branch restores its supporting material.
11. As an operator, I want abandoned uploads and reservations reclaimed, so that failed transfers do not exhaust capacity.
12. As an Administrator, I want usage and connectivity diagnostics without file access, so that I can investigate capacity privately.

## Implementation Decisions

- **D1. Authorization.** Replace reliance on Spec 01’s isolated transfer fixture with product operations. Add PostgreSQL attachment metadata, owning workspace and item, pending reservations and completion state. Check authority for the intended object. Keep bytes in a private RustFS bucket and issue short-lived single-object upload authorizations.
- **D2. Limits.** Add configurable allowed types, size limits and quotas. Reserve capacity safely under concurrent requests. Release failed and expired reservations. Recheck identity, binding, existence, size and type against storage on confirmation. Commit completion and activity once.
- **D3. Browser transfer.** Add work item attachment controls, progress, cancellation, retry and direct transfers via the browser-reachable signing host. Keep internal addresses for server operations. Exclude credentials, tokens and signed query strings from diagnostics.
- **D4. Downloads.** Authorize every request for a new link against the current owning record. Never serve pending files. Refuse new links immediately on revocation. Bound signed downloads to 60 seconds from issue independently of retention. Allow transfers already underway to finish.
- **D5. Recovery.** Follow stable owners across moves, Archive, Trash and restoration. Run retry-safe queue cleanup for abandoned uploads, expired reservations and true orphans. Keep shared and restorable objects. Add safe health and usage diagnostics and operator guidance for both endpoints.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend the isolated browser harness with real RustFS in single-origin and split-host deployments. Upload a known file, interrupt and retry, then compare downloaded bytes. Refuse anonymous access, missing objects, wrong metadata and foreign bindings. Confirm twice and expect one activity entry.
- Race two reservations with room for one. Revoke after issuing a download, refuse the next request immediately and verify the old link fails by 60 seconds. Move the item and compare access from both projects.
- Follow the outbox crash-recovery tests. Interrupt storage, retry cleanup twice with one abandoned, one recent and one retained upload, then restore a folder and read its file. Inspect usage and redacted diagnostics without granting content access.

## Out of Scope

The full storage dashboard and backup commands belong to Spec 19. Later owners such as comments, pages and exports integrate these transfer rules in their own specs.

## Further Notes

Requires Spec 08 and the storage setup planned in 01. See ADRs 0002, 0004 and 0018.

Record the commands, observed results and remaining limitations on this issue before closure.
