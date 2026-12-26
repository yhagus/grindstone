# Spec 17 ticket review

Published breakdown for [Spec 17](spec-17.md) · [#16](https://github.com/yhagus/grindstone/issues/16) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **17.01 · [#100](https://github.com/yhagus/grindstone/issues/100) — Track elapsed work and correct manual entries.** Blocked by [#11](https://github.com/yhagus/grindstone/issues/11), [#12](https://github.com/yhagus/grindstone/issues/12). A project opts into tracking and a contributor records described work manually or with a persistent timer.
2. **17.02 · [#101](https://github.com/yhagus/grindstone/issues/101) — Review and export timesheets within current access.** Blocked by [#100](https://github.com/yhagus/grindstone/issues/100). A reviewer selects a period, compares compatible estimates with actual effort and retrieves authorized totals.
3. **17.03 · [#102](https://github.com/yhagus/grindstone/issues/102) — Preview, pause and resume recurring work.** Blocked by [#11](https://github.com/yhagus/grindstone/issues/11), [#12](https://github.com/yhagus/grindstone/issues/12). A planner sets schedule, destination list, defaults and time zone, then checks the next local dates.
4. **17.04 · [#103](https://github.com/yhagus/grindstone/issues/103) — Create one independent work item per occurrence.** Blocked by [#102](https://github.com/yhagus/grindstone/issues/102). A due schedule creates an item under current access and workflow rules, or explains to the planner why it could not.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3 | D1 | 17.01.1 |
| 4, 5, 6 | D1, D2 | 17.01.2 |
| 7, 8 | D2, D3 | 17.02.1 |
| 6, 9 | D2, D3 | 17.02.2 |
| 10, 11 | D4 | 17.03.1 |
| 11, 12 | D4 | 17.03.2 |
| 12, 13 | D4, D5 | 17.04.1 |
| 14 | D5 | 17.04.2 |

## Blocker changes

The existing direct blockers are unchanged.

## Published issue bodies

### 17.01 · [#100](https://github.com/yhagus/grindstone/issues/100) · Track elapsed work and correct manual entries

#### Parent

[Spec 17](https://github.com/yhagus/grindstone/issues/16)

#### What to build

A project opts into tracking and a contributor records described work manually or with a persistent timer.

Stories: 1, 2, 3, 4, 5, 6

Decisions: D1, D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Run a timed fixture with a pause, reload and resume. Check the exact elapsed duration and ensure a double stop cannot add time twice. Reject invalid or overlapping state changes on the same timer. Work 10 minutes, pause for 5 and resume for 15. Expect 25 recorded minutes after reload.
- [ ] Record a described entry and verify a permitted correction after reload. Separate viewing from editing another person’s entries. Deny an unauthorized change without altering the entry. Disable tracking and verify new entries are blocked.

### 17.02 · [#101](https://github.com/yhagus/grindstone/issues/101) · Review and export timesheets within current access

#### Parent

[Spec 17](https://github.com/yhagus/grindstone/issues/16)

#### What to build

A reviewer selects a period, compares compatible estimates with actual effort and retrieves authorized totals.

Stories: 6, 7, 8, 9

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] A fixture spanning midnight produces the correct daily and weekly totals. Correcting one authorized entry updates the report and downloaded files consistently. Enter 30 minutes either side of local midnight within one week and verify 30 each day and 60 that week. Compare per-person and project totals.
- [ ] A viewer restricted to their own hours cannot infer a teammate's hours from totals or exports. Do not treat size labels or points as hours. Open CSV, XLSX and PDF outputs after correction. Recheck access before issuing each private download.

### 17.03 · [#102](https://github.com/yhagus/grindstone/issues/102) · Preview, pause and resume recurring work

#### Parent

[Spec 17](https://github.com/yhagus/grindstone/issues/16)

#### What to build

A planner sets schedule, destination list, defaults and time zone, then checks the next local dates.

Stories: 10, 11, 12

Decisions: D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Exercise daily, weekly, monthly, quarterly and custom patterns. Preview the next dates for each supported pattern, including a month boundary and a local date change. Saving and reopening produces the same schedule.
- [ ] Reject invalid schedules, inaccessible destinations and foreign defaults. Verify pause and resume preserve saved defaults. Confirm history on actual occurrences in 17.04.

### 17.04 · [#103](https://github.com/yhagus/grindstone/issues/103) · Create one independent work item per occurrence

#### Parent

[Spec 17](https://github.com/yhagus/grindstone/issues/16)

#### What to build

A due schedule creates an item under current access and workflow rules, or explains to the planner why it could not.

Stories: 12, 13, 14

Decisions: D4, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Run two schedulers against the same due time and replay the delivery. Exactly one key and one initial activity exist for the occurrence. The next occurrence gets a separate key, status and history. Complete the first item and edit the schedule. Verify earlier history is unchanged and the next item remains independent.
- [ ] Pausing a schedule or withdrawing permission prevents generation. An invalidated field or missing list is reported visibly without leaving a partial work item. Interrupt after a commit and retry. Check a changed workflow and revoked membership at execution, including safe visible outcomes.
