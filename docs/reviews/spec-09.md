# Spec 09 — Display and filter live work in six layouts

Review copy of [Grindstone #9](https://github.com/yhagus/grindstone/issues/9). GitHub tracks implementation progress.

## Problem Statement

Two teams want different boards over one list. Copying work between views makes their counts disagree, and a board that accepts a forbidden move misrepresents delivery.

## Solution

Let people save independent tabs in six layouts over the same records. Keep every layout synchronized with permitted changes and offer keyboard and touch alternatives.

## User Stories

1. As a member, I want to save multiple Board tabs for one list, so that I can group by status or assignee.
2. As a member, I want to duplicate, order and customize tabs independently, so that one layout change leaves others intact.
3. As a lead, I want to share a view definition, so that each viewer sees only permitted work.
4. As a member, I want nested filters on standard and custom fields, so that I can express complex selections.
5. As a member, I want Me and relative dates resolved for me, so that a shared view remains useful to different people.
6. As a member, I want to recover a view with a removed field, so that I can repair it without losing the rest.
7. As a keyboard user, I want a compact List with stable focus while scrolling, so that I can open an item and return to my place.
8. As a coordinator, I want inline Spreadsheet edits and bulk actions, so that I can update many visible items efficiently.
9. As a Developer, I want to create and move cards on a live Board, so that other viewers see progress without refreshing.
10. As a contributor, I want a rejected move reversed with a reason, so that the board reflects saved status.
11. As a planner, I want Calendar scheduling including undated work, so that I can set and change dates.
12. As a planner, I want a Gantt view of dependencies, so that I can plan delivery order.
13. As a lead, I want a Timeline of resources and periods, so that I can review allocation.
14. As a touch or keyboard user, I want to reschedule and move without dragging, so that I can perform the same operations.
15. As a returning viewer, I want missed events reconciled once, so that I see current records after reconnecting.
16. As a folder guest, I want revocation to stop live updates immediately, so that open connections obey current access.

## Implementation Decisions

- **D1. Queries.** Add a shared typed expression for nested AND/OR, Me, relative dates and standard and custom fields. Check visibility before filtering, sorting, grouping and counting. Reject unsupported operators and hidden properties. Use deterministic cursor order. Reuse the model in My Work, rules and reports.
- **D2. Saved views.** Add named personal and shared definitions for workspace, project, folder and list contexts. Persist layout, filtering, grouping, sorting, visible properties and tab order. Duplicate definitions independently and reference existing items. Handle removed fields and moved folders without broadening visibility.
- **D3. Rows.** Add virtualized List and inline Spreadsheet with column controls and bulk operations. Retain focus, selection and navigation across loads and detail panels. Show conflicts and apply item permissions to every mutation.
- **D4. Board.** Add virtualized columns, counts, ordering and contextual creation. Send drag, keyboard and touch changes through the same protected item operations. Restore rejected cards with an explanation.
- **D5. Scheduling.** Add Calendar, Gantt and Timeline with common date edits, explicit handling of undated items and accessible controls. Hide restricted dependencies and assignees. Respect local date boundaries.
- **D6. Live updates.** Add authenticated Go API connections and Redis distribution across replicas. Reconcile against current records on reconnect and tolerate duplicates. Reevaluate open subscriptions on identity, permission and membership changes. Keep credentials out of URLs and logs.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend API collection tests with tied sort keys and a mixed AND/OR expression. Traverse all pages once for two viewers. Check exact keys and counts, refused filters and a removed field. Open two Boards and verify one item changes in both while grouping stays independent.
- Extend session browser tests with two viewers on separate API instances. Disconnect, change, replay and reconnect. Expect one card. Revoke a membership or switch identity and verify no further private event. Use J/K, Enter and Back across virtualized pages and reject a bulk edit.
- On fresh data complete the first milestone with a Project Manager, assigned Developer, folder guest and a similarly named project in another workspace. Allow Pending → Ready to Test, reject a forbidden move by drag, keyboard and API. Reschedule on Calendar in two time zones and verify Gantt and Timeline after reload.

## Out of Scope

Personal workload aggregation, page synchronization, anonymous publishing and reporting belong to 12, 13, 15 and 16.

## Further Notes

Requires Spec 08. Demonstrate the journey from a clean installation through the live board. See ADRs 0002, 0005, 0006, 0013, 0014 and 0016.

Record the commands, observed results and remaining limitations on this issue before closure.
