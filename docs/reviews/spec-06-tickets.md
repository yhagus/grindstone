# Spec 06 ticket review

Published breakdown for [Spec 06](spec-06.md) · [#6](https://github.com/yhagus/grindstone/issues/6) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **06.01 · [#44](https://github.com/yhagus/grindstone/issues/44) — Create a project with settings and a default list.** Blocked by [#4](https://github.com/yhagus/grindstone/issues/4), [#5](https://github.com/yhagus/grindstone/issues/5). A lead creates a project from the workspace, opens its overview and manages membership, defaults and enabled destinations.
2. **06.02 · [#45](https://github.com/yhagus/grindstone/issues/45) — Nest and move folders and lists without breaking links.** Blocked by [#44](https://github.com/yhagus/grindstone/issues/44). A member creates a tree from the root list, then moves a branch and reopens the original address.
3. **06.03 · [#46](https://github.com/yhagus/grindstone/issues/46) — Share one branch and restrict its descendants.** Blocked by [#45](https://github.com/yhagus/grindstone/issues/45). A manager gives a workspace guest access to Documentation, restricts a child and checks the result as the guest.
4. **06.04 · [#47](https://github.com/yhagus/grindstone/issues/47) — Organize the project tree with keyboard, touch or drag.** Blocked by [#45](https://github.com/yhagus/grindstone/issues/45). A member finds, creates, renames and orders resources from the sidebar without losing selection.
5. **06.05 · [#48](https://github.com/yhagus/grindstone/issues/48) — Archive, trash and restore a project hierarchy.** Blocked by [#46](https://github.com/yhagus/grindstone/issues/46). A member archives work for reference or restores a deleted branch under current access. An authorized manager can purge eligible content.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2 | D1, D4 | 06.01.1 |
| 2, 3 | D1, D5 | 06.01.2 |
| 4, 5, 6 | D2, D4 | 06.02.1 |
| 9 | D2 | 06.02.2 |
| 10, 11 | D3 | 06.03.1 |
| 12 | D2, D3 | 06.03.2 |
| 6, 7 | D4 | 06.04.1 |
| 8, 9 | D2, D4 | 06.04.2 |
| 13, 14 | D6 | 06.05.1 |
| 15 | D6 | 06.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#47](https://github.com/yhagus/grindstone/issues/47) | [#45](https://github.com/yhagus/grindstone/issues/45), [#46](https://github.com/yhagus/grindstone/issues/46) | [#45](https://github.com/yhagus/grindstone/issues/45) | Tree ordering and navigation require real folders. Revoking project access exercises the failure path without waiting for direct folder sharing. |

## Published issue bodies

### 06.01 · [#44](https://github.com/yhagus/grindstone/issues/44) · Create a project with settings and a default list

#### Parent

[Spec 06](https://github.com/yhagus/grindstone/issues/6)

#### What to build

A lead creates a project from the workspace, opens its overview and manages membership, defaults and enabled destinations.

Stories: 1, 2, 3

Decisions: D1, D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] An authorized user creates Atlas with the key ATL and finds a usable root list. Reusing an active identifier in that workspace fails without a partial project. A second workspace may use its own ATL. Set and validate lead, assignee, visibility and time zone through settings and direct requests.
- [ ] Project settings can enable and order features. A project membership or administration grant never exposes another workspace. Revisit an old project link after a rename. Preserve its stable identity. Display only available features in the chosen order, keeping planning at project level as it arrives.

### 06.02 · [#45](https://github.com/yhagus/grindstone/issues/45) · Nest and move folders and lists without breaking links

#### Parent

[Spec 06](https://github.com/yhagus/grindstone/issues/6)

#### What to build

A member creates a tree from the root list, then moves a branch and reopens the original address.

Stories: 4, 5, 6, 9

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Create a nested branch at several depths, move a list and reload its stable URL. Its parent and breadcrumbs change together. The project can still enumerate the list. Allow root and nested lists with no fixed folder depth. Expand the selected path after reload.
- [ ] Reject moves under a descendant, a foreign project or a different workspace. Concurrent opposing moves cannot create a cycle or lose sibling order. Reject an unauthorized source, destination or stale revision without changing the saved tree.

### 06.03 · [#46](https://github.com/yhagus/grindstone/issues/46) · Share one branch and restrict its descendants

#### Parent

[Spec 06](https://github.com/yhagus/grindstone/issues/6)

#### What to build

A manager gives a workspace guest access to Documentation, restricts a child and checks the result as the guest.

Stories: 10, 11, 12

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A client can open Documentation and its allowed children while Development stays absent from trees, counts and direct reads. A restricted nested folder remains private. Limit ancestry to navigation. Compare effective permission preview with the browser, aggregate and direct API.
- [ ] Move a branch into a restricted parent, revoke a direct grant and check warm caches. Preserve unrelated grants and verify the changed ancestry immediately.

### 06.04 · [#47](https://github.com/yhagus/grindstone/issues/47) · Organize the project tree with keyboard, touch or drag

#### Parent

[Spec 06](https://github.com/yhagus/grindstone/issues/6)

#### What to build

A member finds, creates, renames and orders resources from the sidebar without losing selection.

Stories: 6, 7, 8, 9

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Open an accessible nested list by URL. Expand the matching ancestry, show breadcrumbs and keep it selected after reload. Empty and collapsed branches remain navigable. Exercise filtering, quick creation, inline rename, menus, hover controls, icons, pins and remembered branch state.
- [ ] A keyboard or touch user can move a list without dragging. Failed operations recover the last saved order and do not reveal a now-hidden branch. Compare persisted order across input methods and reload. Check lost project access during a move.

### 06.05 · [#48](https://github.com/yhagus/grindstone/issues/48) · Archive, trash and restore a project hierarchy

#### Parent

[Spec 06](https://github.com/yhagus/grindstone/issues/6)

#### What to build

A member archives work for reference or restores a deleted branch under current access. An authorized manager can purge eligible content.

Stories: 13, 14, 15

Decisions: D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Restore a folder and its dependent lists together without resurrecting a separately deleted child or changing another project. Restoring into an invalid parent gives a recoverable error. Verify a restored restricted branch and its stable URLs through the browser.
- [ ] Archiving never starts deletion retention. Unauthorized purge fails. A fixture on either side of the retention cutoff demonstrates the cleanup behavior. Start at 30 days, change the retention period and retry the scheduled cleanup. Confirm explicit purge permission and unchanged unrelated content.
