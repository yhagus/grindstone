# Spec 03 ticket review

Published breakdown for [Spec 03](spec-03.md) · [#3](https://github.com/yhagus/grindstone/issues/3) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **03.01 · [#32](https://github.com/yhagus/grindstone/issues/32) — Create a workspace and appoint its first Staff owner.** Blocked by [#2](https://github.com/yhagus/grindstone/issues/2). An authorized creator chooses an eligible owner and a unique readable address in the dashboard and opens the new workspace.
2. **03.02 · [#33](https://github.com/yhagus/grindstone/issues/33) — Invite, list and remove workspace members.** Blocked by [#32](https://github.com/yhagus/grindstone/issues/32). A membership manager reviews members and pending invitations, admits an intended Staff user and withdraws access without affecting another organization.
3. **03.03 · [#34](https://github.com/yhagus/grindstone/issues/34) — Transfer ownership and protect the current owner.** Blocked by [#33](https://github.com/yhagus/grindstone/issues/33). A Workspace Owner can recover control, appoint a successor and then leave. Daily access remains separate from ownership.
4. **03.04 · [#35](https://github.com/yhagus/grindstone/issues/35) — Switch workspaces and reload a readable address.** Blocked by [#33](https://github.com/yhagus/grindstone/issues/33). A Staff user sees their available workspaces or an empty state, then switches without carrying private results across organizations.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3, 15 | D1, D2 | 03.01.1 |
| 4, 5 | D1, D3 | 03.01.2 |
| 7, 8 | D1, D4 | 03.02.1 |
| 9, 11 | D4, D6 | 03.02.2 |
| 7, 11 | D4, D6 | 03.02.3 |
| 12, 13 | D5 | 03.03.1 |
| 12, 13, 14 | D5 | 03.03.2 |
| 6, 10 | D3, D6 | 03.04.1 |
| 10, 11, 15 | D6 | 03.04.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#35](https://github.com/yhagus/grindstone/issues/35) | [#33](https://github.com/yhagus/grindstone/issues/33), [#32](https://github.com/yhagus/grindstone/issues/32) | [#33](https://github.com/yhagus/grindstone/issues/33) | Joining two workspaces already requires creation through #33. |

## Published issue bodies

### 03.01 · [#32](https://github.com/yhagus/grindstone/issues/32) · Create a workspace and appoint its first Staff owner

#### Parent

[Spec 03](https://github.com/yhagus/grindstone/issues/3)

#### What to build

An authorized creator chooses an eligible owner and a unique readable address in the dashboard and opens the new workspace.

Stories: 1, 2, 3, 4, 5, 15

Decisions: D1, D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] An installation Administrator can designate eligible Staff as owner. Creation grants no Staff content access to that Administrator. An unprivileged Staff request fails. Repeat with and without an explicit Staff installation grant through both dashboards and scoped API operations.
- [ ] Reject conflicting and reserved slugs. On a failed owner assignment, roll back both workspace and membership. A slug rename preserves existing links. Use UUIDv7 records and matching workspace references. Reserve admin and api. Reopen an alias after renaming and verify the stable workspace ID.

### 03.02 · [#33](https://github.com/yhagus/grindstone/issues/33) · Invite, list and remove workspace members

#### Parent

[Spec 03](https://github.com/yhagus/grindstone/issues/3)

#### What to build

A membership manager reviews members and pending invitations, admits an intended Staff user and withdraws access without affecting another organization.

Stories: 7, 8, 9, 11

Decisions: D1, D4, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Invite a new account through the onboarding flow and an existing Staff user through their own sign-in. Only the intended eligible person can accept. List the two memberships independently.
- [ ] Invite one Staff user into two workspaces, remove them from one and verify the other remains accessible. A stale or replayed invitation cannot restore a revoked grant. Verify withdrawal before acceptance and current authority on every change.
- [ ] A nonmember cannot inspect invitations or enumerate members using a workspace ID. Failed membership changes leave no partial records. Check the member list, counts and cached screens after removal.

### 03.03 · [#34](https://github.com/yhagus/grindstone/issues/34) · Transfer ownership and protect the current owner

#### Parent

[Spec 03](https://github.com/yhagus/grindstone/issues/3)

#### What to build

A Workspace Owner can recover control, appoint a successor and then leave. Daily access remains separate from ownership.

Stories: 12, 13, 14

Decisions: D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] The current owner cannot leave, be removed or lose eligibility before transfer. Reject a successor from another workspace and reject competing stale transfers. Test the same guard through account administration including loss of Staff eligibility.
- [ ] A successful transfer leaves one owner and permits the former owner to leave. A role name or permission edit cannot transfer ownership. Retain recovery authority independently of daily grants. Verify the audit entry identifies both parties and initiating actor. Repeat the rename with the actual role editor in Spec 04.

### 03.04 · [#35](https://github.com/yhagus/grindstone/issues/35) · Switch workspaces and reload a readable address

#### Parent

[Spec 03](https://github.com/yhagus/grindstone/issues/3)

#### What to build

A Staff user sees their available workspaces or an empty state, then switches without carrying private results across organizations.

Stories: 6, 10, 11, 15

Decisions: D3, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Show an empty state for zero memberships. Open a workspace slug, switch, reload and follow an old address after rename. Keep the chosen stable API scope.
- [ ] A user with two memberships can switch between them without mixing cached results. A stale link after membership loss shows no workspace content. Attempt a direct foreign ID and verify no private result.
