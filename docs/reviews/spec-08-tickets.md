# Spec 08 ticket review

Published breakdown for [Spec 08](spec-08.md) · [#8](https://github.com/yhagus/grindstone/issues/8) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **08.01 · [#54](https://github.com/yhagus/grindstone/issues/54) — Choose a project’s types, labels and ranked priorities.** Blocked by [#7](https://github.com/yhagus/grindstone/issues/7). A lead configures available types, labels and priorities and previews the choices contributors will receive.
2. **08.02 · [#55](https://github.com/yhagus/grindstone/issues/55) — Configure reusable fields and list-specific defaults.** Blocked by [#7](https://github.com/yhagus/grindstone/issues/7). A field manager defines each supported field family, enables it selectively and checks the form preview.
3. **08.03 · [#56](https://github.com/yhagus/grindstone/issues/56) — Create a work item and find it by project key.** Blocked by [#54](https://github.com/yhagus/grindstone/issues/54). A contributor creates a work item in a list and finds it by key and in All Work Items. Include basic editing and history from the first save.
4. **08.04 · [#57](https://github.com/yhagus/grindstone/issues/57) — Edit typed values and enforce an assigned transition.** Blocked by [#55](https://github.com/yhagus/grindstone/issues/55), [#56](https://github.com/yhagus/grindstone/issues/56). An assigned Developer sees editable properties, corrects missing fields and hands work to QA under the actual workflow.
5. **08.05 · [#58](https://github.com/yhagus/grindstone/issues/58) — Create from context, resume a draft and create another.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A contributor starts from the top bar, keyboard, list or template, leaves a draft and resumes it without losing context.
6. **08.09 · [#122](https://github.com/yhagus/grindstone/issues/122) — Edit one item in a panel, modal or full page.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A user switches presentation without losing the selected item, rearranges properties and returns to the original list.
7. **08.06 · [#59](https://github.com/yhagus/grindstone/issues/59) — Create nested sub-items and enforce parent completion.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A planner creates an independent hierarchy and sees how unfinished children affect completion.
8. **08.10 · [#123](https://github.com/yhagus/grindstone/issues/123) — Link related work across projects without changing parentage.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A planner defines named links and views each direction while private targets stay hidden.
9. **08.07 · [#60](https://github.com/yhagus/grindstone/issues/60) — Move items between lists and projects with permanent aliases.** Blocked by [#57](https://github.com/yhagus/grindstone/issues/57). A project manager maps incompatible values, moves one or many items and follows the original key under destination permissions.
10. **08.08 · [#61](https://github.com/yhagus/grindstone/issues/61) — Review history and recover archived or deleted work.** Blocked by [#59](https://github.com/yhagus/grindstone/issues/59), [#60](https://github.com/yhagus/grindstone/issues/60), [#123](https://github.com/yhagus/grindstone/issues/123). A member reviews changes, archives an item and restores a hierarchy without reviving earlier deletions.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2 | D1 | 08.01.1 |
| 1, 2 | D1 | 08.01.2 |
| 3, 4 | D2 | 08.02.1 |
| 4, 5 | D2 | 08.02.2 |
| 6, 7 | D3 | 08.03.1 |
| 16, 22 | D4, D9 | 08.03.2 |
| 3, 4, 5 | D2, D4 | 08.04.1 |
| 14, 15 | D4 | 08.04.2 |
| 8, 9 | D5 | 08.05.1 |
| 8, 16 | D4, D5 | 08.05.2 |
| 10, 11, 13 | D6 | 08.09.1 |
| 12, 16 | D4, D6 | 08.09.2 |
| 17 | D3, D7 | 08.06.1 |
| 14, 17 | D4, D7 | 08.06.2 |
| 18 | D7 | 08.10.1 |
| 5, 18 | D4, D7 | 08.10.2 |
| 19, 20 | D8 | 08.07.1 |
| 21, 22 | D8, D9 | 08.07.2 |
| 5, 22 | D9 | 08.08.1 |
| 21, 23 | D8, D9 | 08.08.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| [#55](https://github.com/yhagus/grindstone/issues/55) | [#54](https://github.com/yhagus/grindstone/issues/54) | [#7](https://github.com/yhagus/grindstone/issues/7) | Field definitions and list activation can be previewed independently of the type catalog. |
| 08.09 · [#122](https://github.com/yhagus/grindstone/issues/122) | New | [#57](https://github.com/yhagus/grindstone/issues/57) | #58 keeps contextual creation and drafts. Presentation, history navigation and inline conflicts get a separate browser journey. |
| 08.10 · [#123](https://github.com/yhagus/grindstone/issues/123) | New | [#57](https://github.com/yhagus/grindstone/issues/57) | #59 keeps parentage and completion. Relationships have separate direction and endpoint checks. |
| [#60](https://github.com/yhagus/grindstone/issues/60) | [#57](https://github.com/yhagus/grindstone/issues/57), [#59](https://github.com/yhagus/grindstone/issues/59) | [#57](https://github.com/yhagus/grindstone/issues/57) | Moves require typed values and workflow checks. Independent parentage and relationship editing can proceed alongside moves. |
| [#61](https://github.com/yhagus/grindstone/issues/61) | [#58](https://github.com/yhagus/grindstone/issues/58), [#60](https://github.com/yhagus/grindstone/issues/60) | [#59](https://github.com/yhagus/grindstone/issues/59), [#60](https://github.com/yhagus/grindstone/issues/60), [#123](https://github.com/yhagus/grindstone/issues/123) | Restoration and history exercise hierarchy, aliases and relationships. Draft creation is independent. |

## Published issue bodies

### 08.01 · [#54](https://github.com/yhagus/grindstone/issues/54) · Choose a project’s types, labels and ranked priorities

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A lead configures available types, labels and priorities and previews the choices contributors will receive.

Stories: 1, 2

Decisions: D1

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Use all six type and five priority defaults in the parent. Edit names, icons, colors, descriptions and priority rank. A team adds a type and ranks Blocker ahead of Urgent. A project can restrict the available types, and a disabled type is absent from the available choices. Check the creation restriction with the real form in 08.03.
- [ ] Seed reruns preserve custom choices. Check that names do not confer behavior and that a foreign workspace's values are rejected. Verify project labels remain local after reload.

### 08.02 · [#55](https://github.com/yhagus/grindstone/issues/55) · Configure reusable fields and list-specific defaults

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A field manager defines each supported field family, enables it selectively and checks the form preview.

Stories: 3, 4, 5

Decisions: D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Enable a required Environment select and a default Reviewer for one list. Another list may omit those fields. Creating a field requires no new migration. Exercise all parent field types, typed values and flexible configuration, including multiple selection, users and work item references.
- [ ] Reject invalid defaults, unknown options and unauthorized definition changes. A field may be hidden independently of the surrounding record. Preserve existing definitions on failed edits. Inspect a restricted preview and check persisted settings after reload.

### 08.03 · [#56](https://github.com/yhagus/grindstone/issues/56) · Create a work item and find it by project key

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A contributor creates a work item in a list and finds it by key and in All Work Items. Include basic editing and history from the first save.

Stories: 6, 7, 16, 22

Decisions: D3, D4, D9

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Concurrent creation in different lists yields unique keys for the project. Reject invalid dates and a primary assignee outside the selected assignees. An inaccessible list cannot be targeted. Verify one owning list, project totals, title, description, status, type, dates, labels, priority and multiple assignees through the browser and API. Reject disabled types and expose the initial item details by stable ID and readable key.
- [ ] Use optimistic concurrency for structured edits. Two priority writes from one revision leave the first change and report the conflict to the second caller. Failure rolls back activity and events. Retain unsaved input and verify the creation and change entries show actor and time. Keep unavailable operations denied until their rules ship.

### 08.04 · [#57](https://github.com/yhagus/grindstone/issues/57) · Edit typed values and enforce an assigned transition

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

An assigned Developer sees editable properties, corrects missing fields and hands work to QA under the actual workflow.

Stories: 3, 4, 5, 14, 15

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Reject malformed field values and foreign users or relationships. A hidden field is absent from responses, available actions and rendered details. Add the necessary migration tests. Verify defaults, required values, field-level controls, indexed typed comparisons and all supported field families through the real form.
- [ ] Allow an assigned Developer to move Pending to Ready to Test with all required data. Deny the same request on an unassigned item and reject a mixed forbidden title edit without advancing status. Reject the reverse direction. Inspect status, history and pending effects after failure. Recheck changed authority at submission. Verify missing QA, acceptance criteria and review link using real items.

### 08.05 · [#58](https://github.com/yhagus/grindstone/issues/58) · Create from context, resume a draft and create another

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A contributor starts from the top bar, keyboard, list or template, leaves a draft and resumes it without losing context.

Stories: 8, 9, 16

Decisions: D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Create from the keyboard and a list with sensible project and list defaults. Save a draft, resume, submit and create another. Preserve input after a rejected save. Check template reuse and authorized defaults. Recheck destination access on resume. A rejected creation keeps the draft.
- [ ] Submit the resumed draft once and confirm one new key. The next form uses the intended location without copying forbidden values. Connect board, comment and page entry points in their own features.

### 08.09 · [#122](https://github.com/yhagus/grindstone/issues/122) · Edit one item in a panel, modal or full page

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A user switches presentation without losing the selected item, rearranges properties and returns to the original list.

Stories: 10, 11, 12, 13, 16

Decisions: D4, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Start in a desktop panel. Switch to a centered modal and full page, reload a key link, then use Back. Reopen in the remembered mode and verify full-screen mobile details.
- [ ] Expand and collapse sections, change property order and autosave permitted edits. Reload to verify persistence. A stale or denied save explains the conflict and preserves unsaved input.

### 08.06 · [#59](https://github.com/yhagus/grindstone/issues/59) · Create nested sub-items and enforce parent completion

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A planner creates an independent hierarchy and sees how unfinished children affect completion.

Stories: 14, 17

Decisions: D3, D4, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Create three nested levels with distinct keys, dates, priorities, assignees and statuses. Reject an ancestor cycle through direct requests. Show the hierarchy and changes in details.
- [ ] Use actual children to prove Allow, Warn with explicit confirmation and Block. Mandatory completion still wins. Match form and API behavior.

### 08.10 · [#123](https://github.com/yhagus/grindstone/issues/123) · Link related work across projects without changing parentage

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A planner defines named links and views each direction while private targets stay hidden.

Stories: 5, 18

Decisions: D4, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Exercise Blocks, Relates to, Duplicates and Depends on with the parent’s inverse meanings. Add a custom link, remove it and verify unchanged parentage and recorded history.
- [ ] Link two projects in one workspace, deny a foreign workspace and check both endpoint permissions. Withhold hidden titles in relationship controls and history. Enforce a required relationship on transition.

### 08.07 · [#60](https://github.com/yhagus/grindstone/issues/60) · Move items between lists and projects with permanent aliases

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A project manager maps incompatible values, moves one or many items and follows the original key under destination permissions.

Stories: 19, 20, 21, 22

Decisions: D8, D9

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A missing status, type or required-field mapping prevents a partial move. A user with only origin access cannot read the new location. Attachments and discussion follow the item as those features ship. Exercise both source and destination checks. In the same project retain keys and record list and status mappings with historical labels.
- [ ] Moving between two lists preserves ATL-42. Moving to project LAB creates a LAB key and ATL-42 resolves to the same item for eligible readers. Old keys are never recycled, including after another move. Also follow ATL-142 through two project changes. Verify stable identity, unchanged earlier activity and access through every old key.

### 08.08 · [#61](https://github.com/yhagus/grindstone/issues/61) · Review history and recover archived or deleted work

#### Parent

[Spec 08](https://github.com/yhagus/grindstone/issues/8)

#### What to build

A member reviews changes, archives an item and restores a hierarchy without reviving earlier deletions.

Stories: 5, 21, 22, 23

Decisions: D8, D9

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Show actor, time and before/after data for field, assignment, status, hierarchy and movement events. A status rename leaves earlier history readable. Mask fields the viewer lacks permission to read. Include creation, relationships and moves. Check chronological cursor pages independently of audit logs and retain old status names after replacement.
- [ ] An archived item can return to active work. Recover a deleted subtree without reviving an independently deleted descendant. Scheduled cleanup respects retention. Check ID aliases and unrelated history after permanent deletion. Verify the purge permission, unchanged unrelated history and no reuse of historical keys.
