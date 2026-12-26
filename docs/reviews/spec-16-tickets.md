# Spec 16 ticket review

Published breakdown for [Spec 16](spec-16.md) · [#17](https://github.com/yhagus/grindstone/issues/17) · [All 20 specs](v1-tickets.md). The parent defines the full requirements. GitHub tracks implementation progress.

## Published breakdown

1. **16.01 · [#95](https://github.com/yhagus/grindstone/issues/95) — Search accessible workspace content from the keyboard.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A member finds work from the palette using an exact key, an old alias or text in a permitted document.
2. **16.02 · [#96](https://github.com/yhagus/grindstone/issues/96) — Compare live delivery with closed cycle commitments.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A planner opens burndown, burnup, scope change, velocity and throughput reports with supporting records.
3. **16.06 · [#132](https://github.com/yhagus/grindstone/issues/132) — Measure lead time, cycle time, aging and bottlenecks.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A lead compares time since creation with time since work started and identifies where open items wait.
4. **16.03 · [#97](https://github.com/yhagus/grindstone/issues/97) — Compare workload, actual effort and approval duration.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A manager opens built-in reports and drills into permitted assignments, actual time and review steps.
5. **16.04 · [#98](https://github.com/yhagus/grindstone/issues/98) — Save a custom report and reuse its presentation.** Blocked by [#96](https://github.com/yhagus/grindstone/issues/96), [#97](https://github.com/yhagus/grindstone/issues/97), [#132](https://github.com/yhagus/grindstone/issues/132). An analyst combines measures, periods, filters, grouping and segments into a reusable report.
6. **16.07 · [#133](https://github.com/yhagus/grindstone/issues/133) — Arrange and share reporting dashboards.** Blocked by [#98](https://github.com/yhagus/grindstone/issues/98). A viewer adds saved reports as movable widgets, then shares a definition while results remain personal to each viewer’s access.
7. **16.08 · [#134](https://github.com/yhagus/grindstone/issues/134) — Download authorized work items and audit history.** Blocked by [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16). A member exports visible work and an authorized operator exports audit events using separate permissions.
8. **16.05 · [#99](https://github.com/yhagus/grindstone/issues/99) — Schedule and retrieve permission-aware reports.** Blocked by [#133](https://github.com/yhagus/grindstone/issues/133), [#134](https://github.com/yhagus/grindstone/issues/134). A viewer schedules a report and compares downloaded results with the dashboard, details and export history.

## Coverage map

**All stories and decisions have acceptance checks.** The last number in each reference identifies the checkbox in the issue body below. A story or decision can require several checks.

| Stories | Decisions | Ticket and check |
| --- | --- | --- |
| 1, 2, 3 | D1 | 16.01.1 |
| 4 | D1, D2 | 16.01.2 |
| 5, 6, 12 | D3 | 16.02.1 |
| 12 | D2, D3 | 16.02.2 |
| 7, 8 | D3 | 16.06.1 |
| 7, 8 | D2, D3 | 16.06.2 |
| 9, 10 | D4 | 16.03.1 |
| 11, 17 | D2, D4 | 16.03.2 |
| 13, 14 | D5 | 16.04.1 |
| 13, 17 | D2, D5 | 16.04.2 |
| 15, 16 | D5 | 16.07.1 |
| 16, 17 | D2, D5 | 16.07.2 |
| 17, 19 | D2, D6 | 16.08.1 |
| 19 | D6, D7 | 16.08.2 |
| 17, 18 | D5, D6, D7 | 16.05.1 |
| 18, 19 | D2, D7 | 16.05.2 |

## Blocker changes

| Ticket | Before | Published blockers | Why |
| --- | --- | --- | --- |
| 16.06 · [#132](https://github.com/yhagus/grindstone/issues/132) | New | [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16) | #96 keeps cycle charts. Duration measures use dated history and can proceed separately. |
| [#97](https://github.com/yhagus/grindstone/issues/97) | [#96](https://github.com/yhagus/grindstone/issues/96) | [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16) | Time and review data are ready under the two reporting prerequisites. Cycle charts can proceed separately. |
| [#98](https://github.com/yhagus/grindstone/issues/98) | [#97](https://github.com/yhagus/grindstone/issues/97), [#96](https://github.com/yhagus/grindstone/issues/96) | [#96](https://github.com/yhagus/grindstone/issues/96), [#97](https://github.com/yhagus/grindstone/issues/97), [#132](https://github.com/yhagus/grindstone/issues/132) | The selectable measures come from delivery, duration and team reports. |
| 16.07 · [#133](https://github.com/yhagus/grindstone/issues/133) | New | [#98](https://github.com/yhagus/grindstone/issues/98) | #98 keeps the report builder. Shared dashboards verify persisted layout and per-viewer results. |
| 16.08 · [#134](https://github.com/yhagus/grindstone/issues/134) | New | [#15](https://github.com/yhagus/grindstone/issues/15), [#16](https://github.com/yhagus/grindstone/issues/16) | #99 keeps scheduled reporting. Item and audit downloads establish independently authorized file generation. |
| [#99](https://github.com/yhagus/grindstone/issues/99) | [#98](https://github.com/yhagus/grindstone/issues/98), [#97](https://github.com/yhagus/grindstone/issues/97) | [#133](https://github.com/yhagus/grindstone/issues/133), [#134](https://github.com/yhagus/grindstone/issues/134) | Compare scheduled output with dashboard details and reuse private file generation. Both earlier report tasks are covered transitively. |

## Published issue bodies

### 16.01 · [#95](https://github.com/yhagus/grindstone/issues/95) · Search accessible workspace content from the keyboard

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A member finds work from the palette using an exact key, an old alias or text in a permitted document.

Stories: 1, 2, 3, 4

Decisions: D1, D2

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Index all parent search targets in PostgreSQL, including members, views, modules and conversations. Search for an exact key and a phrase in page content, then rename, move or remove the records and verify the corresponding results. A key alias opens the current item only for authorized users. Traverse recent entries and commands from the keyboard.
- [ ] Revoke access and check titles, excerpts, counts, recent entries and autocomplete. Switching workspace changes the search boundary immediately. Test English and Indonesian text without a separate search service. Check that a private page never appears in another viewer’s suggestions.

### 16.02 · [#96](https://github.com/yhagus/grindstone/issues/96) · Compare live delivery with closed cycle commitments

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A planner opens burndown, burnup, scope change, velocity and throughput reports with supporting records.

Stories: 5, 6, 12

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Build a dated fixture with carryover, a reopened item, cancelled work, a mid-cycle addition and a removal. Assert each report against independent literal counts and durations. Check all five measures, comparing live category behavior to closed snapshots.
- [ ] After closure, changing a category leaves its past snapshot intact. Losing access still changes visible aggregates. Handle empty selections and disallow filters based on hidden fields. Drill into the rows behind the chart and verify carryover stays in history.

### 16.06 · [#132](https://github.com/yhagus/grindstone/issues/132) · Measure lead time, cycle time, aging and bottlenecks

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A lead compares time since creation with time since work started and identifies where open items wait.

Stories: 7, 8

Decisions: D2, D3

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Show all four reports and detail rows for a dated fixture. Verify an item created on day one, started on day three and completed on day six takes five days from creation and three from start at equal clock times.
- [ ] Assert exact open age and time per status for waiting and reopened items. Filter by date, remove access to one branch and check counts, durations and empty results.

### 16.03 · [#97](https://github.com/yhagus/grindstone/issues/97) · Compare workload, actual effort and approval duration

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A manager opens built-in reports and drills into permitted assignments, actual time and review steps.

Stories: 9, 10, 11, 17

Decisions: D2, D4

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Use a known fixture to account for unassigned, jointly assigned and completed items. Show time in comparable units and distinguish projects with estimates or tracking disabled. Compare project and period filters with literal known entries. Never add points to hours.
- [ ] Trace one approval through parallel and sequential steps. Verify a filtered chart, its detail table and totals agree. A restricted field contributes no data or grouping options. Use known timestamps to verify elapsed review time and filter inaccessible records before grouping.

### 16.04 · [#98](https://github.com/yhagus/grindstone/issues/98) · Save a custom report and reuse its presentation

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

An analyst combines measures, periods, filters, grouping and segments into a reusable report.

Stories: 13, 14, 17

Decisions: D2, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Create a 30-day count by assignee and priority, then save and reopen table, bar, line, pie and numerical presentations. Check filters and period boundaries after reload.
- [ ] Verify the supporting rows and displayed result agree. Reject a now-hidden grouping field without revealing previous results or counts.

### 16.07 · [#133](https://github.com/yhagus/grindstone/issues/133) · Arrange and share reporting dashboards

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A viewer adds saved reports as movable widgets, then shares a definition while results remain personal to each viewer’s access.

Stories: 15, 16, 17

Decisions: D2, D5

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Create personal, shared workspace and project dashboards. Move and resize widgets by pointer, keyboard and touch. Verify the layout on reopen.
- [ ] Hide three of ten overdue items and expect seven in the second viewer’s widget and details. Revoke a fourth and expect six. Keep a hidden cost field out of every grouping.

### 16.08 · [#134](https://github.com/yhagus/grindstone/issues/134) · Download authorized work items and audit history

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A member exports visible work and an authorized operator exports audit events using separate permissions.

Stories: 17, 19

Decisions: D2, D6, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Open CSV, XLSX and JSON work item files and CSV and JSON audit files. Verify multilingual text, dates, row counts, hidden fields and refusal of audit access to a regular member.
- [ ] Generate large files through the queue and private RustFS. Check history and expiry. Recheck rights at generation and download. A stale artifact containing newly hidden data cannot receive a new link.

### 16.05 · [#99](https://github.com/yhagus/grindstone/issues/99) · Schedule and retrieve permission-aware reports

#### Parent

[Spec 16](https://github.com/yhagus/grindstone/issues/17)

#### What to build

A viewer schedules a report and compares downloaded results with the dashboard, details and export history.

Stories: 17, 18, 19

Decisions: D2, D5, D6, D7

Check literal outcomes through public operations. For UI changes, use Chromium against the real API in English and Bahasa Indonesia. Verify schema changes on fresh and upgraded data and regenerate affected contracts.

#### Acceptance criteria

- [ ] Reuse authorized timesheet CSV, XLSX and PDF and page Markdown and PDF. Generate reports as CSV, XLSX and PDF. Open generated files and compare content with the authorized view, including hidden fields, dates, multilingual text and the seven-item restricted fixture. A replay creates no duplicate business effect. Expect seven permitted overdue items in the file and one history result after a retry.
- [ ] Check authority at generation and download. Revoked access cannot retrieve previously generated hidden data. Enforce the 60-second signed download limit and separate artifact retention cleanup. Run a scheduled export with access lost while queued. Verify expiration under configurable retention independently of link expiry.
