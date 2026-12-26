# Spec 07 — Design reusable workflows and control status transitions

Review copy of [Grindstone #7](https://github.com/yhagus/grindstone/issues/7). GitHub tracks implementation progress.

## Problem Statement

Teams share a delivery process but some lists need a different one. A status rename must preserve permissions, and a newly drawn transition must never silently authorize an action.

## Solution

Let teams define workflows, reporting categories and directed transitions once, apply them to projects or lists and preview the consequences of changing them.

## User Stories

1. As a workspace manager, I want editable starting categories, so that I can describe our process in our own language.
2. As a reporting lead, I want category behavior independent of labels, so that renaming Testing cannot alter progress.
3. As a workflow designer, I want to add Verification and count it as started, so that I can distinguish review from development.
4. As a workflow designer, I want invalid reporting combinations rejected, so that one status cannot count as both completed and cancelled.
5. As a project lead, I want to reuse a workspace workflow across projects, so that I maintain one process.
6. As a list manager, I want an override that survives a project default change, so that a specialist list can keep its process.
7. As a designer, I want ordered, colored statuses with stable identity, so that renaming a status preserves its transitions.
8. As a designer, I want to draw a one-way transition or configure it by keyboard, so that I can express the exact route.
9. As a role manager, I want a permission matrix synchronized with the designer, so that I can review grants in either place.
10. As a Developer, I want permission to advance work separately from general editing, so that I can hand off a completed change.
11. As a reviewer, I want requirements for fields, relationships and finished sub-items, so that incomplete work cannot pass a mandatory check.
12. As a contributor, I want an explanation of missing requirements, so that I know what to fix.
13. As a team lead, I want to allow, warn or block unfinished children, so that parent completion follows our policy.
14. As a designer, I want to preview usage before retiring a status, so that I can plan replacements without losing history.
15. As a member, I want stale decisions rechecked on submission, so that a preview cannot override a later change.

## Implementation Decisions

- **D1. Categories.** Add workspace category, workflow and status records and protected management operations. Explicitly seed editable Backlog and Unstarted with all flags off, Started for work in progress, Completed for success and Cancelled for exclusion from targets. Permit at most one of is_started, is_completed and is_cancelled. Preserve edits on reseed.
- **D2. Selection.** Give every status one same-workspace category, name, color and display order. Add project default and optional list override with an effective workflow lookup. Keep identities stable and prevent dangling or foreign references.
- **D3. Directed grants.** Add a visual designer, keyboard controls and role matrix over one set of directed edges and grants. Require both endpoints in the same workflow. New edges grant nothing to ordinary roles. Check delegation on individual and bulk edits. Reverse direction and general edits require independent grants.
- **D4. Requirements.** Add protected validation and preview of standard and custom values, relationships and child completion. Explain unmet checks without revealing hidden data. Check review-link presence locally. Recheck grant, current status and requirements at execution. Integrate actual values in 08 and approvals in 14.
- **D5. Parent completion.** On entry to a completed category support Allow, Warn and Block. Default to Warn and require explicit confirmation. Mandatory completion of all children takes precedence.
- **D6. Change impact.** Preview affected projects, lists, items, transitions and automation references as each becomes available. Revalidate before applying a change. Require valid replacement mappings for affected items, including bulk moves. Preserve previous labels in history and avoid transferring unrelated grants. Apply category changes to live reporting only.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend role and seed tests. Create Verification, reject two active flags, accept none and repeat seed after reorder. Use two projects and one override, then change the default and verify only inheriting lists follow.
- In Chromium draw Pending → Ready to Test, verify zero initial ordinary grants and add Developer through the matrix. Rename Testing, check both editors and reject reverse, foreign and excessive grants.
- Use temporary item data in public workflow checks for missing QA, acceptance criteria, a review link and unfinished children. Exercise all three policies and mandatory completion. Change permissions after preview. Cancel a replacement, then apply a valid mapping and inspect earlier history. Repeat through real items in 08.

## Out of Scope

Work item storage and forms belong to 08, closed cycle snapshots to 11 and approval execution and automation references to 14. No external repository lookup.

## Further Notes

Requires Spec 06. A status category describes reporting behavior and never grants a transition. See ADRs 0006, 0007, 0009 and 0012.

Record the commands, observed results and remaining limitations on this issue before closure.
