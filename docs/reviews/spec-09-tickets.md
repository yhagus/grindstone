# Spec 09 ticket review

Published breakdown for [Spec 09](spec-09.md) · [#9](https://github.com/yhagus/grindstone/issues/9) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **09.01 · [#62](https://github.com/yhagus/grindstone/issues/62) — Find accessible work with nested filters.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A member builds an AND/OR expression in All Work Items and sees a stable set of matching rows across pages.
2. **09.02 · [#63](https://github.com/yhagus/grindstone/issues/63) — Save and share independent view tabs.** Blocked by [#62](https://github.com/yhagus/grindstone/issues/62). A member saves a List tab, duplicates it, changes its presentation and shares a definition without sharing private work.
3. **09.03 · [#64](https://github.com/yhagus/grindstone/issues/64) — Browse a virtualized List without losing focus.** Blocked by [#63](https://github.com/yhagus/grindstone/issues/63). A keyboard user moves through compact groups, chooses columns and returns from details to the selected row.
4. **09.07 · [#124](https://github.com/yhagus/grindstone/issues/124) — Edit rows and bulk selections in Spreadsheet.** Blocked by [#63](https://github.com/yhagus/grindstone/issues/63). A member displays chosen properties as columns and edits individual fields or selected rows within current authority.
5. **09.04 · [#65](https://github.com/yhagus/grindstone/issues/65) — Keep two viewers synchronized after reconnecting.** Blocked by [#63](https://github.com/yhagus/grindstone/issues/63). Two viewers watch a saved tab across Go API replicas and recover current results after a disconnect.
6. **09.05 · [#66](https://github.com/yhagus/grindstone/issues/66) — Move cards on independent live Boards.** Blocked by [#65](https://github.com/yhagus/grindstone/issues/65). A Developer creates a card inline and changes its status while another viewer watches a differently grouped board.
7. **09.06 · [#67](https://github.com/yhagus/grindstone/issues/67) — Schedule dated and undated work on Calendar.** Blocked by [#65](https://github.com/yhagus/grindstone/issues/65). A planner sets dates on Calendar and sees the same change on a second browser.
8. **09.08 · [#125](https://github.com/yhagus/grindstone/issues/125) — Plan dependencies on Gantt.** Blocked by [#67](https://github.com/yhagus/grindstone/issues/67). A planner sees scheduled work and permitted dependencies, then adjusts dates from Gantt.
9. **09.09 · [#126](https://github.com/yhagus/grindstone/issues/126) — Review allocation on Timeline.** Blocked by [#67](https://github.com/yhagus/grindstone/issues/67). A lead reviews work by resource and period, then reschedules without disclosing hidden assignments.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 4, 5 | D1 | 09.01.1 |
| 4, 5 | D1 | 09.01.2 |
| 2, 3 | D2 | 09.02.1 |
| 3, 6 | D2 | 09.02.2 |
| 7 | D3 | 09.03.1 |
| 7, 8 | D3 | 09.03.2 |
| 8 | D3 | 09.07.1 |
| 8 | D3 | 09.07.2 |
| 15 | D6 | 09.04.1 |
| 16 | D6 | 09.04.2 |
| 1, 2, 9 | D2, D4, D6 | 09.05.1 |
| 9, 10, 14 | D4 | 09.05.2 |
| 9, 16 | D4, D6 | 09.05.3 |
| 11, 14 | D5, D6 | 09.06.1 |
| 11, 14 | D5 | 09.06.2 |
| 12, 14 | D5 | 09.08.1 |
| 12, 14 | D5 | 09.08.2 |
| 13, 14 | D5 | 09.09.1 |
| 13, 14 | D5 | 09.09.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 09.07 · [#124](https://github.com/yhagus/grindstone/issues/124) | New | [#63](https://github.com/yhagus/grindstone/issues/63) | #64 keeps List focus and paging. Spreadsheet verifies bulk and inline changes. |
| [#66](https://github.com/yhagus/grindstone/issues/66) | [#64](https://github.com/yhagus/grindstone/issues/64), [#65](https://github.com/yhagus/grindstone/issues/65) | [#65](https://github.com/yhagus/grindstone/issues/65) | The live tab supplies saved definitions and delivery. Cards have their own input controls and can ship independently of List. |
| [#67](https://github.com/yhagus/grindstone/issues/67) | [#63](https://github.com/yhagus/grindstone/issues/63), [#65](https://github.com/yhagus/grindstone/issues/65) | [#65](https://github.com/yhagus/grindstone/issues/65) | The live tab already depends on saved views. |
| 09.08 · [#125](https://github.com/yhagus/grindstone/issues/125) | New | [#67](https://github.com/yhagus/grindstone/issues/67) | #67 supplies date controls. Gantt adds dependency visibility and scheduling. |
| 09.09 · [#126](https://github.com/yhagus/grindstone/issues/126) | New | [#67](https://github.com/yhagus/grindstone/issues/67) | #67 supplies date controls. Timeline verifies resource allocation and restricted assignees. |

## Published issue bodies

### 09.01 · [#62](https://github.com/yhagus/grindstone/issues/62) · Find accessible work with nested filters

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A member builds an AND/OR expression in All Work Items and sees a stable set of matching rows across pages.

Stories: 4, 5

Decisions: D1

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Seed matching and nonmatching records with equal sort keys. Traverse every page once and show the exact permitted set for a mixed AND/OR filter. Resolve Me and relative dates for each viewer. Check exact keys over tied sort values with standard and custom fields.
- [ ] Reject unsupported operators and restricted fields without leaking counts. Test the same expression with two different viewers. Make it reusable for reports, My Work and automations. Apply permission restrictions before grouping, ordering and totals. Use the same expression in the UI and API.

### 09.02 · [#63](https://github.com/yhagus/grindstone/issues/63) · Save and share independent view tabs

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A member saves a List tab, duplicates it, changes its presentation and shares a definition without sharing private work.

Stories: 2, 3, 6

Decisions: D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Save and reopen named personal and shared views across workspace, project, folder and list contexts. Arrange tabs and independently change filters, grouping, sort order and visible properties.
- [ ] Sharing a view never gives access to a hidden source item. A removed custom field produces a recoverable view state. Verify access after moving a folder. Test a second viewer with narrower access and repair a removed-field reference without discarding valid choices.

### 09.03 · [#64](https://github.com/yhagus/grindstone/issues/64) · Browse a virtualized List without losing focus

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A keyboard user moves through compact groups, chooses columns and returns from details to the selected row.

Stories: 7, 8

Decisions: D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Scroll a large fixture across page boundaries without duplicated rows. Use J/K and Enter to open a selected row and Back to return to its previous view. Test grouped rows with selected properties across several cursor pages.
- [ ] Inline edit a permitted value, reload and see it persist. Restore focus and show a conflict on a stale or forbidden edit.

### 09.07 · [#124](https://github.com/yhagus/grindstone/issues/124) · Edit rows and bulk selections in Spreadsheet

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A member displays chosen properties as columns and edits individual fields or selected rows within current authority.

Stories: 8

Decisions: D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Change column order and edit across page boundaries. Reopen the tab and verify allowed updates on the same underlying items.
- [ ] Refuse a forbidden bulk action and a stale save through the UI and API. Preserve the saved values, focus and usable selection.

### 09.04 · [#65](https://github.com/yhagus/grindstone/issues/65) · Keep two viewers synchronized after reconnecting

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

Two viewers watch a saved tab across Go API replicas and recover current results after a disconnect.

Stories: 15, 16

Decisions: D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Two sessions observing one item see an authorized update without refreshing. A disconnected viewer recovers current data on reconnection. Duplicate delivery leaves one visible item. Exercise Redis distribution and inspect both the edited row and count after reconnect.
- [ ] Revoke membership or switch identities mid-connection. Further private events stop immediately and rejoining requires valid authorization. Keep connection credentials out of URLs and logs. Also narrow a grant while connected and check no subsequent private update appears.

### 09.05 · [#66](https://github.com/yhagus/grindstone/issues/66) · Move cards on independent live Boards

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A Developer creates a card inline and changes its status while another viewer watches a differently grouped board.

Stories: 1, 2, 9, 10, 14, 16

Decisions: D2, D4, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Open status and assignee tabs on one list. Duplicate and reorder them. Verify one shared item, independent grouping, virtualized columns and live counts. Keep inline creation defaults scoped to the list.
- [ ] Drag, use keyboard and use touch. Move a card from Pending to Ready to Test and see both viewers update. A denied drop returns to its original column with an explanation. No forbidden transition succeeds through keyboard or direct requests.
- [ ] Complete the first milestone on fresh data with a project manager, a narrowly authorized Developer, a folder-only guest and a similarly named project in a second workspace. Run from clean setup, revoke access mid-session and verify no further private changes appear.

### 09.06 · [#67](https://github.com/yhagus/grindstone/issues/67) · Schedule dated and undated work on Calendar

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A planner sets dates on Calendar and sees the same change on a second browser.

Stories: 11, 14

Decisions: D5, D6

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Find an undated item, schedule by drag and by non-drag controls, and compare stored dates after reload across two time zones.
- [ ] Keep the original dates after a conflicting or unauthorized change. Show the reason and preserve accessible focus on touch and keyboard.

### 09.08 · [#125](https://github.com/yhagus/grindstone/issues/125) · Plan dependencies on Gantt

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A planner sees scheduled work and permitted dependencies, then adjusts dates from Gantt.

Stories: 12, 14

Decisions: D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Render a Calendar change after reload. Change dates by drag and keyboard, include undated work and confirm Calendar updates without refresh.
- [ ] Hide restricted links, rows and counts. Reject a forbidden reschedule without changing stored dates. Exercise touch controls.

### 09.09 · [#126](https://github.com/yhagus/grindstone/issues/126) · Review allocation on Timeline

#### Parent

[Spec 09](https://github.com/yhagus/grindstone/issues/9)

#### What to build

A lead reviews work by resource and period, then reschedules without disclosing hidden assignments.

Stories: 13, 14

Decisions: D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Compare dated and undated rows with Calendar. Verify drag, keyboard and touch date changes after reload and live in a second session.
- [ ] Check two time zones, hidden assignees, unrelated projects and permitted totals. Reject a stale edit without replacing current dates.
