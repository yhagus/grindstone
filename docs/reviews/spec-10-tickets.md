# Spec 10 ticket review

Published breakdown for [Spec 10](spec-10.md) · [#10](https://github.com/yhagus/grindstone/issues/10) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **10.01 · [#68](https://github.com/yhagus/grindstone/issues/68) — Attach a verified file to a work item.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A contributor checks upload limits in the item form, sends one file directly to private RustFS and sees it appear only after confirmation.
2. **10.02 · [#69](https://github.com/yhagus/grindstone/issues/69) — Retry a browser transfer and enforce download expiry.** Blocked by [#68](https://github.com/yhagus/grindstone/issues/68). A reader retrieves the original bytes while a contributor can interrupt, cancel and retry an upload without exposing credentials.
3. **10.03 · [#70](https://github.com/yhagus/grindstone/issues/70) — Keep retained files and reclaim abandoned uploads.** Blocked by [#68](https://github.com/yhagus/grindstone/issues/68). Files follow their owning record through moves and recovery while the queue/scheduler releases only unneeded space.
4. **10.04 · [#71](https://github.com/yhagus/grindstone/issues/71) — Diagnose storage and verify restored files.** Blocked by [#69](https://github.com/yhagus/grindstone/issues/69), [#70](https://github.com/yhagus/grindstone/issues/70). An Administrator checks storage usage privately and a permitted member retrieves a restored attachment.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 4, 5 | D1, D2, D3 | 10.01.1 |
| 2, 4 | D1, D2 | 10.01.2 |
| 3, 6 | D3, D4 | 10.02.1 |
| 7, 8 | D4 | 10.02.2 |
| 9, 10 | D5 | 10.03.1 |
| 11 | D2, D5 | 10.03.2 |
| 3, 9, 10 | D3, D4, D5 | 10.04.1 |
| 12 | D1, D5 | 10.04.2 |

## Blocker changes

The existing direct blockers are unchanged.

## Published issue bodies

### 10.01 · [#68](https://github.com/yhagus/grindstone/issues/68) · Attach a verified file to a work item

#### Parent

[Spec 10](https://github.com/yhagus/grindstone/issues/10)

#### What to build

A contributor checks upload limits in the item form, sends one file directly to private RustFS and sees it appear only after confirmation.

Stories: 1, 2, 4, 5

Decisions: D1, D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Issue a short-lived upload for one object. A successful confirmation persists verified metadata exactly once. Reject a missing object, a size or type mismatch, a foreign owner and a different workspace ID. Pending objects cannot be downloaded. Confirm twice and see one completed file and one activity with actor and time.
- [ ] Enforce allowed file types, size limits and quota reservations even for concurrent uploads. No storage credential reaches a browser or application log. Race two uploads with room for one. Verify feedback before transfer and reclaim failed or expired reservations.

### 10.02 · [#69](https://github.com/yhagus/grindstone/issues/69) · Retry a browser transfer and enforce download expiry

#### Parent

[Spec 10](https://github.com/yhagus/grindstone/issues/10)

#### What to build

A reader retrieves the original bytes while a contributor can interrupt, cancel and retry an upload without exposing credentials.

Stories: 3, 6, 7, 8

Decisions: D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Show progress, cancel and retry a transfer. Use a real browser to upload and retrieve identical bytes through an externally reachable signed host. Check production-style proxy and split-origin routing. Anonymous access to private objects fails. Check identical bytes after a delayed confirmation.
- [ ] Immediately after revocation refuse a new URL. A previously issued download URL expires within 60 seconds of issue, independently of object retention. Allow an in-progress transfer to finish. Deny downloads of pending files and check expiry with the real RustFS endpoint.

### 10.03 · [#70](https://github.com/yhagus/grindstone/issues/70) · Keep retained files and reclaim abandoned uploads

#### Parent

[Spec 10](https://github.com/yhagus/grindstone/issues/10)

#### What to build

Files follow their owning record through moves and recovery while the queue/scheduler releases only unneeded space.

Stories: 9, 10, 11

Decisions: D2, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Verify retained metadata under destination permissions after a cross-project move, Archive, Trash and restoration. Check a shared reference survives removal of one owner.
- [ ] Prepare old incomplete, recently pending and confirmed fixtures. Run cleanup twice. Only eligible objects and reservations disappear. A transient storage outage leaves a retriable operation. Include one expired reservation and one restorable file. Compare quota before and after retries.

### 10.04 · [#71](https://github.com/yhagus/grindstone/issues/71) · Diagnose storage and verify restored files

#### Parent

[Spec 10](https://github.com/yhagus/grindstone/issues/10)

#### What to build

An Administrator checks storage usage privately and a permitted member retrieves a restored attachment.

Stories: 3, 9, 10, 12

Decisions: D1, D3, D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Recover from interrupted upload and delayed confirmation without duplicate activity or lost quota. Test that moving or restoring a tree respects current permissions on its contents. Download identical bytes after restoring a hierarchy, then deny a new link to a former reader.
- [ ] An operator can establish storage health and usage without retrieving attachment content. Verify that signed query strings, tokens and object credentials stay out of diagnostics. Document both endpoints, file limits and quota recovery. Simulate a lost storage connection.
