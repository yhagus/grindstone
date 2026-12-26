# Spec 11 — Plan cycles and modules and preserve closed results

Review copy of [Grindstone #11](https://github.com/yhagus/grindstone/issues/11). GitHub tracks implementation progress.

## Problem Statement

A project can plan work across lists and folders, yet its delivery periods and deliverables rarely follow the same boundaries. Reclassifying a status today should not change what the team completed last month.

## Solution

Let a project plan cycles, group work into independent modules and choose a suitable estimation scale. Preserve the facts at closure and use current permissions whenever someone views them.

## User Stories

1. As a workspace planner, I want reusable estimation scales, so that projects can choose appropriate units.
2. As a project lead, I want to select a scale or disable estimation, so that contributors see only applicable values.
3. As a contributor, I want to estimate in the item editor, so that planners can compare similar work.
4. As a planner, I want to schedule future cycles with dates and an owner, so that teams can see upcoming commitments.
5. As a planner, I want to select work across accessible lists and folders, so that one cycle can span the project.
6. As a project lead, I want overlapping cycles disabled by default, so that accidental date conflicts are caught.
7. As a lead of parallel teams, I want to enable overlap explicitly, so that teams can plan simultaneous cycles.
8. As a planner, I want one active cycle per item, so that parallel plans cannot count the same commitment twice.
9. As a module lead, I want to describe a deliverable with members, dates, links and progress, so that I can follow work across cycles.
10. As a contributor, I want one item in several modules, so that I can contribute to multiple deliverables without copies.
11. As a module lead, I want to archive and restore a module, so that its work items remain available.
12. As a manager, I want progress, workload and scope changes, so that I can compare the plan to delivery.
13. As a planner, I want to close a cycle and carry unfinished work forward, so that I keep the original commitment visible.
14. As a reviewer, I want closed totals stable after workflow edits, so that historic reports remain meaningful.
15. As a guest, I want totals limited to my current access, so that historic and live charts protect private work.

## Implementation Decisions

- **D1. Scales.** Add workspace Fibonacci and linear points, T-shirt sizes, hours, days and custom values. Persist a project choice or disabled state and stable item values. Preserve estimates through label changes. Validate scope and value. Compare counts or compatible numeric units only.
- **D2. Cycles.** Add project cycles with name, description, owner, dates, future scheduling and membership across accessible lists. Validate dates and forbid overlap unless enabled. Enforce one active membership per item during assignment and activation, including races.
- **D3. Modules.** Add project modules with lead, members, description, dates, status, links and progress. Model many memberships independently of cycles and list ownership. Support removal, archiving and restoration without deleting items.
- **D4. Planning screens.** Add Cycles and Modules under each project, versioned operations and item properties. Support filtering by cycle, module and estimate in item selection. Integrate with the shared view filters as Spec 09 ships. Show progress, workload distribution and scope changes using current permissions and category behavior.
- **D5. Closure.** Capture membership, scope changes, estimates, status behavior and results as a durable Cycle Snapshot. Transfer unfinished work once to a valid future cycle of the same project. Retain previous membership and make closure and transfer safe to repeat. Filter historical details and totals with current access.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend database and role tests with three projects using points, sizes and disabled estimates. Reject foreign or invalid values. Rename a scale label and check the earlier estimate. Reject an overlap, enable it, then race assignments and expect one active membership.
- In the browser place an item in two modules across a plan spanning two cycles. Remove one association, archive and restore the other and check key, list, workload and guest counts. Reject a foreign project item.
- Close with 25 completed items and one unfinished. Retry closure and carryover and verify one new membership with original history intact. Reclassify completion as started. The full viewer still sees 25 at closure. Hide three completed items and expect 22 for the restricted viewer.

## Out of Scope

Time entries and timesheets arrive in 17. Reporting dashboards and exported cycle analysis arrive in 16.

## Further Notes

Requires Spec 08. Planning can proceed alongside views and files. Connect layout filters as Spec 09 arrives. See ADRs 0007, 0009 and 0014.

Record the commands, observed results and remaining limitations on this issue before closure.
