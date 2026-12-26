# Spec 11 ticket review

Published breakdown for [Spec 11](spec-11.md) · [#11](https://github.com/yhagus/grindstone/issues/11) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **11.01 · [#72](https://github.com/yhagus/grindstone/issues/72) — Estimate work using the project’s selected scale.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A planner defines a reusable scale and a contributor saves an estimate on an item.
2. **11.02 · [#73](https://github.com/yhagus/grindstone/issues/73) — Schedule cycles and keep active commitments unique.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A planner assigns visible work across lists to dated cycles and enables parallel team schedules only when needed.
3. **11.03 · [#74](https://github.com/yhagus/grindstone/issues/74) — Track deliverables across lists with modules.** Blocked by [#8](https://github.com/yhagus/grindstone/issues/8). A lead adds members, status, dates, description and links to a module, then tracks a deliverable independently of list membership.
4. **11.04 · [#75](https://github.com/yhagus/grindstone/issues/75) — Close a cycle and carry unfinished work forward.** Blocked by [#72](https://github.com/yhagus/grindstone/issues/72), [#73](https://github.com/yhagus/grindstone/issues/73). A planner compares progress and workload, closes a cycle and moves its unfinished commitment to a valid future cycle.
5. **11.05 · [#127](https://github.com/yhagus/grindstone/issues/127) — Filter real planning data across cycles and modules.** Blocked by [#73](https://github.com/yhagus/grindstone/issues/73), [#74](https://github.com/yhagus/grindstone/issues/74), [#72](https://github.com/yhagus/grindstone/issues/72), [#62](https://github.com/yhagus/grindstone/issues/62). A member selects one module across two cycles and combines cycle, module and estimate criteria in the shared filters.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3 | D1 | 11.01.1 |
| 1, 3, 12 | D1, D4 | 11.01.2 |
| 4, 5, 6, 7 | D2, D4 | 11.02.1 |
| 5, 8 | D2 | 11.02.2 |
| 9, 10, 11 | D3, D4 | 11.03.1 |
| 12, 15 | D3, D4 | 11.03.2 |
| 12, 14, 15 | D4, D5 | 11.04.1 |
| 13, 14 | D5 | 11.04.2 |
| 3, 10, 12 | D1, D3, D4 | 11.05.1 |
| 12, 15 | D2, D4 | 11.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 11.05 · [#127](https://github.com/yhagus/grindstone/issues/127) | New | [#73](https://github.com/yhagus/grindstone/issues/73), [#74](https://github.com/yhagus/grindstone/issues/74), [#72](https://github.com/yhagus/grindstone/issues/72), [#62](https://github.com/yhagus/grindstone/issues/62) | #72–#74 can start independently after Spec 08. This join checks their real planning data against the shared filter from #62. |

## Published issue bodies

### 11.01 · [#72](https://github.com/yhagus/grindstone/issues/72) · Estimate work using the project’s selected scale

#### Parent

[Spec 11](https://github.com/yhagus/grindstone/issues/11)

#### What to build

A planner defines a reusable scale and a contributor saves an estimate on an item.

Stories: 1, 2, 3, 12

Decisions: D1, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Configure two projects with different scales and one with estimation disabled. Reject values outside the selected scale and references to another workspace. Offer Fibonacci, linear, T-shirt, hours, days and custom values. Confirm editor and API agree.
- [ ] A team can change a display label without losing prior estimates. Verify both count-based progress and compatible numeric estimates without adding incomparable units. Verify item selection by estimate without requiring the later reporting dashboard.

### 11.02 · [#73](https://github.com/yhagus/grindstone/issues/73) · Schedule cycles and keep active commitments unique

#### Parent

[Spec 11](https://github.com/yhagus/grindstone/issues/11)

#### What to build

A planner assigns visible work across lists to dated cycles and enables parallel team schedules only when needed.

Stories: 4, 5, 6, 7, 8

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Enter a name, description, owner and dates in Cycles. Schedule a future period and filter work across two visible folders. Reject overlapping cycle dates by default. Enable parallel cycles, then verify two teams can schedule overlapping periods. An item still belongs to at most one active cycle.
- [ ] A race between assignments cannot violate that constraint. An unauthorized member or an item from another project cannot join the cycle. Race assignment and activation through public operations and expect one active membership. Verify invalid dates are rejected.

### 11.03 · [#74](https://github.com/yhagus/grindstone/issues/74) · Track deliverables across lists with modules

#### Parent

[Spec 11](https://github.com/yhagus/grindstone/issues/11)

#### What to build

A lead adds members, status, dates, description and links to a module, then tracks a deliverable independently of list membership.

Stories: 9, 10, 11, 12, 15

Decisions: D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] An item in two modules contributes to each. Removing one link leaves the other module, project key and list untouched. Archive and restore a module without deleting its items. Filter items in Modules and verify the item editor reflects both associations.
- [ ] A guest with a single branch sees only permitted progress and links. Compare against a broader viewer. Preserve independent module membership on list changes. Test cross-cycle selection in 11.05.

### 11.04 · [#75](https://github.com/yhagus/grindstone/issues/75) · Close a cycle and carry unfinished work forward

#### Parent

[Spec 11](https://github.com/yhagus/grindstone/issues/11)

#### What to build

A planner compares progress and workload, closes a cycle and moves its unfinished commitment to a valid future cycle.

Stories: 12, 13, 14, 15

Decisions: D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Close a cycle with 25 completed items. Later changing the completion category leaves the historical total at 25 for the same fully authorized viewer. A restricted viewer sees only their allowed subset. Hide three of the 25 after closure and expect 22. Use current behavior for live charts. Verify scope changes, estimates and membership history.
- [ ] Transfer unfinished items once while retaining history. Reject a foreign or invalid destination. Retrying close or transfer produces no duplicate memberships or snapshots. Reopen both periods after retry and check original history and one destination membership.

### 11.05 · [#127](https://github.com/yhagus/grindstone/issues/127) · Filter real planning data across cycles and modules

#### Parent

[Spec 11](https://github.com/yhagus/grindstone/issues/11)

#### What to build

A member selects one module across two cycles and combines cycle, module and estimate criteria in the shared filters.

Stories: 3, 10, 12, 15

Decisions: D1, D2, D3, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Use real planning fields in a nested expression. One item in two modules contributes once to matching rows. Check each cycle independently and preserve the item key.
- [ ] Compare progress and filtered results for a branch guest and a project lead. Restricted rows, estimates and counts stay private after a membership change.
