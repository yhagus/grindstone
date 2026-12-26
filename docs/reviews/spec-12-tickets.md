# Spec 12 ticket review

Published breakdown for [Spec 12](spec-12.md) · [#12](https://github.com/yhagus/grindstone/issues/12) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **12.01 · [#76](https://github.com/yhagus/grindstone/issues/76) — Discuss a work item with formatted replies and files.** Blocked by [#9](https://github.com/yhagus/grindstone/issues/9), [#10](https://github.com/yhagus/grindstone/issues/10). Members share a rich description, discuss it live and manage a thread with appropriately limited editor controls.
2. **12.02 · [#77](https://github.com/yhagus/grindstone/issues/77) — Follow an item and manage a live personal Inbox.** Blocked by [#76](https://github.com/yhagus/grindstone/issues/76). Subscribers see committed changes in a grouped Inbox that they can clear independently of the work.
3. **12.03 · [#78](https://github.com/yhagus/grindstone/issues/78) — Assign a comment and convert it once.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). An eligible recipient opens an assigned comment in Inbox, plans a work item and returns to the original discussion.
4. **12.04 · [#79](https://github.com/yhagus/grindstone/issues/79) — Schedule a private reminder in local time.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). A member schedules a standalone reminder or links one to a comment or work item, then receives it privately in Inbox.
5. **12.06 · [#128](https://github.com/yhagus/grindstone/issues/128) — Choose delivery by event and project.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). A member controls immediate alerts, quiet hours and digests with project overrides and optional configured email or browser push.
6. **12.05 · [#80](https://github.com/yhagus/grindstone/issues/80) — Plan the day in My Work.** Blocked by [#77](https://github.com/yhagus/grindstone/issues/77). A member switches personal workload views, saves a filter and changes a permitted due date from List, Board or Calendar.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3 | D1 | 12.01.1 |
| 1, 3 | D1 | 12.01.2 |
| 4, 5, 6, 11 | D2, D3 | 12.02.1 |
| 5, 13 | D2 | 12.02.2 |
| 7, 8 | D4 | 12.03.1 |
| 6, 7, 8, 13 | D2, D4 | 12.03.2 |
| 11, 12 | D6 | 12.04.1 |
| 12, 13 | D2, D6 | 12.04.2 |
| 9, 10, 11 | D5 | 12.06.1 |
| 10, 13 | D2, D5 | 12.06.2 |
| 14, 15 | D7 | 12.05.1 |
| 15, 16 | D7 | 12.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 12.06 · [#128](https://github.com/yhagus/grindstone/issues/128) | New | [#77](https://github.com/yhagus/grindstone/issues/77) | #79 keeps reminders. Preferences, quiet hours and digests use real notifications from #77. |
| [#80](https://github.com/yhagus/grindstone/issues/80) | [#78](https://github.com/yhagus/grindstone/issues/78), [#77](https://github.com/yhagus/grindstone/issues/77) | [#77](https://github.com/yhagus/grindstone/issues/77) | My Work uses subscriptions and existing item assignments. A comment conversion is unnecessary. |

## Published issue bodies

### 12.01 · [#76](https://github.com/yhagus/grindstone/issues/76) · Discuss a work item with formatted replies and files

#### Parent

[Spec 12](https://github.com/yhagus/grindstone/issues/12)

#### What to build

Members share a rich description, discuss it live and manage a thread with appropriately limited editor controls.

Stories: 1, 2, 3

Decisions: D1

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Two browsers see a thread, edit and resolve it. A repeated reaction produces the intended count. Removing a comment preserves unrelated replies according to the documented thread behavior. Check formatting, mentions, replies, reactions, pinning, deletion and reopening across cursor pages. Preserve unrelated replies.
- [ ] A guest can comment only on accessible items. An inaccessible attachment or mention cannot be used to reveal private content. A new comment is reflected in item activity. Move the item and check discussion and attachments follow current rights.

### 12.02 · [#77](https://github.com/yhagus/grindstone/issues/77) · Follow an item and manage a live personal Inbox

#### Parent

[Spec 12](https://github.com/yhagus/grindstone/issues/12)

#### What to build

Subscribers see committed changes in a grouped Inbox that they can clear independently of the work.

Stories: 4, 5, 6, 11, 13

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Follow and unfollow an item. Exercise all nine Inbox views, including empty Assigned Comments and Reminders until their producers ship. Check cursor pages, source links, bulk read, snooze and archive without mail or push. Two recipients have independent counts. Archiving a thread's notification leaves its discussion and work item open. Duplicate delivery and reconnect leave one notification per recipient and event.
- [ ] Check access when delivering, opening and rendering previews. Membership removal clears stale private previews and stops delivery to already connected users. Race revocation with a queued update and reconnect. Verify no leaked source details or extra counts.

### 12.03 · [#78](https://github.com/yhagus/grindstone/issues/78) · Assign a comment and convert it once

#### Parent

[Spec 12](https://github.com/yhagus/grindstone/issues/12)

#### What to build

An eligible recipient opens an assigned comment in Inbox, plans a work item and returns to the original discussion.

Stories: 6, 7, 8, 13

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A recipient can open the assigned comment from Inbox, create a work item with an authorized destination and return to the original thread. Retrying creation cannot duplicate that item. Confirm the destination workflow and required field checks apply.
- [ ] Reject assignment to a user without access. Archiving the notification does not resolve the assignment. Permission loss blocks conversion and hides the source. Check a forbidden destination leaves both the thread and notification intact.

### 12.04 · [#79](https://github.com/yhagus/grindstone/issues/79) · Schedule a private reminder in local time

#### Parent

[Spec 12](https://github.com/yhagus/grindstone/issues/12)

#### What to build

A member schedules a standalone reminder or links one to a comment or work item, then receives it privately in Inbox.

Stories: 11, 12, 13

Decisions: D2, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A reminder fires once across scheduler restarts, with the correct local time, without changing the item deadline. A second user cannot see it. Cancelling it prevents delivery. Cover both standalone and linked prompts around local midnight with no external channel.
- [ ] Withdraw access before delivery and verify no private preview. Confirm the original date and discussion are unchanged. Connect page reminders when Pages ships.

### 12.06 · [#128](https://github.com/yhagus/grindstone/issues/128) · Choose delivery by event and project

#### Parent

[Spec 12](https://github.com/yhagus/grindstone/issues/12)

#### What to build

A member controls immediate alerts, quiet hours and digests with project overrides and optional configured email or browser push.

Stories: 9, 10, 11, 13

Decisions: D2, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Test assignment, mention, reply, status, due date and subscription events. Compare two projects, muted events, immediate delivery and quiet hours. Inbox still works with external channels disabled.
- [ ] Inspect one daily digest after retry and removal of a project grant. Check captured mail and a controlled push destination only when enabled. Add approval events with Spec 14.

### 12.05 · [#80](https://github.com/yhagus/grindstone/issues/80) · Plan the day in My Work

#### Parent

[Spec 12](https://github.com/yhagus/grindstone/issues/12)

#### What to build

A member switches personal workload views, saves a filter and changes a permitted due date from List, Board or Calendar.

Stories: 14, 15, 16

Decisions: D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Verify Today, Overdue, Upcoming, No due date, Created by me, Subscribed, Delegated by me and Completed against literal item keys around local midnight. Switch workspace and verify items and saved filters are isolated. Clearing Inbox never completes an item. Personal filters respect hidden fields and active membership.
- [ ] An item appears in the correct date group in the user's time zone. Reschedule using drag or keyboard and verify the work item itself changed. A forbidden edit leaves the old date intact. Check touch controls, all three layouts and restoration of personal filters.
