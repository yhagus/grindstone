# Spec 16 — Search the workspace and report only visible data

Review copy of [Grindstone #17](https://github.com/yhagus/grindstone/issues/17). GitHub tracks implementation progress.

## Problem Statement

A shared dashboard can disclose private work through a total, a grouping option or an export. Teams also need to find current and historical work without searching outside their workspace.

## Solution

Search from the command palette and build reports from records and fields the viewer may use. Keep widgets, details and downloads consistent, including historical results after permissions change.

## User Stories

1. As a member, I want to search the current workspace from the keyboard, so that I can reach work without knowing its location.
2. As a contributor, I want exact keys and permanent aliases to find moved items, so that I can follow an old reference.
3. As a reader, I want page text, comments and titles included in search, so that I can recover the reason behind a decision.
4. As a member, I want recent results and snippets refreshed after access changes, so that the palette cannot reveal private information.
5. As a planner, I want burndown, burnup and scope changes, so that I can compare commitments with remaining and delivered work.
6. As a lead, I want velocity and throughput, so that I can assess delivery by cycle and period.
7. As a lead, I want lead time and cycle time, so that I can distinguish waiting from time after work starts.
8. As a manager, I want aging and bottlenecks, so that I can see where open work waits.
9. As a planner, I want workload including unassigned and shared items, so that I can review distribution.
10. As a manager, I want estimated and actual effort in comparable units, so that I can investigate variance.
11. As a reviewer, I want approval duration across parallel and sequential steps, so that I can see review delays.
12. As a cycle reviewer, I want closed cycle results calculated at closure, so that later workflow edits leave prior results intact.
13. As an analyst, I want to combine a measure, period, grouping, segment and filters, so that I can answer a team-specific question.
14. As an analyst, I want to save tables, charts and numerical summaries, so that I can reuse a report.
15. As a member, I want to arrange and resize widgets on my own dashboard, so that I can monitor what matters to me.
16. As a project lead, I want to share a reporting dashboard definition, so that colleagues see results under their own permissions.
17. As a viewer, I want matching totals in widgets, details and files, so that I can trust a drill-down.
18. As an authorized user, I want to schedule a report and inspect export history, so that I can retrieve current results later.
19. As a data owner, I want expired or unauthorized files unavailable for new downloads, so that old exports cannot bypass access changes.

## Implementation Decisions

- **D1. Search.** Add PostgreSQL full-text indexes and protected search operations. Cover projects, folders, lists, work item keys and titles, page titles and current text, comments, members, cycles, modules and saved views. Match keys and aliases exactly. Update after moves, edits and removals. Extend the palette with recent searches, keyboard results and contextual commands.
- **D2. Visibility.** Resolve current workspace, record and field rights before matching, suggesting, filtering, ordering, grouping, counting or exporting. Apply the same rule to snippets, recent entries and drill-downs. Reuse nested typed filters. Sharing a definition never grants source rights.
- **D3. Delivery measures.** Add burndown, burnup, scope changes, velocity, throughput, lead time from creation, cycle time from start, aging and status bottlenecks. Use dated history and live category behavior for active work and Cycle Snapshots at closure. Apply current viewer permissions to both.
- **D4. Team measures.** Add workload by assignee, actual versus estimated time and approval duration. Account explicitly for unassigned and multiple assignees, disabled tracking and incompatible units. Show the period, grouping, segmentation and supporting rows for each measure.
- **D5. Reports.** Add Analytics, saved custom report definitions and protected operations. Select measure, grouping, segment, filters, period and table, bar, line, pie or number presentation. Add personal, project and shared workspace Reporting Dashboards with movable, resizable widgets and keyboard and touch alternatives.
- **D6. Formats.** Provide work items as CSV, XLSX and JSON, reports and timesheets as CSV, XLSX and PDF, pages as Markdown and PDF and authorized audit logs as CSV and JSON. Reuse page and time exports. Add a protected audit export operation over existing audit events. Keep installation audit authority distinct from workspace reporting. The full audit screen follows in Spec 19.
- **D7. Scheduled outputs.** Add export history, configurable retention and scheduled reporting. Use the queue/scheduler and private RustFS for large and scheduled files. Recheck current authority at generation and every download request, refusing stale artifacts containing newly hidden data. Expire signed downloads within 60 seconds and clean up retained files separately. Deduplicate retries.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend the browser and API suites with English and Indonesian phrases, an exact key, an alias and a private page. Rename, move, remove and revoke, then inspect excerpts, counts, recent entries, autocomplete and workspace switches.
- Use dated records with carryover, reopened and cancelled work, scope additions and removals, shared assignments, time entries and parallel then sequential approvals. Write independent literal counts and durations for every built-in measure. Include empty results, a category change after closure and later permission loss.
- Save a 30-day count by assignee and priority, rearrange by keyboard and touch and reopen as a second user. Hide three of ten overdue items and expect seven in widget, details and export. A hidden cost field contributes no value or grouping option.
- Follow the outbox recovery suite for scheduled retries. Read every format and verify actual content, multilingual text and dates. Revoke before generation and again before download. Check history, 60-second link expiry and separate file cleanup.

## Out of Scope

A separate search service, public reporting dashboards and third-party analytics providers are excluded. Time collection belongs to 17.

## Further Notes

Requires Specs 15 and 17. GitHub #16 contains the time and recurrence prerequisite. See ADRs 0009, 0013, 0014, 0017 and 0018.

Record the commands, observed results and remaining limitations on this issue before closure.
