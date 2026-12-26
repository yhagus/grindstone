# Spec 06 — Organize projects, folders, lists and restricted branches

Review copy of [Grindstone #6](https://github.com/yhagus/grindstone/issues/6). GitHub tracks implementation progress.

## Problem Statement

A project team wants nested folders for its own work and a way to share just Documentation with a client. Reorganizing the tree must preserve links without exposing a neighboring branch or losing recoverable work.

## Solution

Give each project a default list and a navigable tree. Let authorized members move, order, share, archive and recover branches while access follows the current location.

## User Stories

1. As a project lead, I want a project with a readable identifier and an immediate root list, so that I can organize work from day one.
2. As a project lead, I want to set visibility, lead, default assignee and time zone, so that the project has appropriate defaults.
3. As a project lead, I want to enable and order features, so that members see the tools we use.
4. As a member, I want to nest folders as deeply as needed, so that the tree reflects our organization.
5. As a member, I want to put lists at the root or inside folders, so that each team can choose its own structure.
6. As a member, I want a stable list address and current breadcrumbs, so that a move does not break my bookmark.
7. As a member, I want search, quick creation, inline rename, icons and pins, so that I can manage a busy tree.
8. As a keyboard or touch user, I want an alternative to dragging, so that I can move and reorder resources.
9. As a project manager, I want invalid and competing moves rejected safely, so that the tree stays connected and ordered.
10. As a guest, I want to reach a directly shared folder through minimal ancestry, so that I can work without learning about siblings.
11. As a folder manager, I want to restrict a nested branch, so that broader grants stop there.
12. As a manager, I want moves and revocation to update access immediately, so that cached trees cannot bypass the new boundary.
13. As a member, I want to archive a project for reference, so that setting work aside does not start deletion.
14. As a member, I want to restore a deleted branch together, so that I can undo a mistake without reviving separately deleted work.
15. As a retention manager, I want permission-controlled purge and scheduled cleanup, so that only eligible records disappear.

## Implementation Decisions

- **D1. Projects.** Add workspace-scoped project, membership, feature settings, folder and list records and versioned operations. Create a project and its root list atomically. Use stable IDs, unique workspace-local identifiers and permanent references for renamed addresses. Validate lead, default assignee, time zone and visibility.
- **D2. Hierarchy.** Allow arbitrary folder depth and ordered sibling lists and folders within one project. Check ancestry, source and destination rights and current revisions under concurrent changes. Reject recursive, foreign and conflicting moves. Keep planning features at project level.
- **D3. Access.** Use the Spec 04 evaluator for project membership, direct folder grants, restricted descendants and navigation. Filter counts and direct reads. Recompute affected access and cached ancestry on moves and revocation without erasing unrelated grants.
- **D4. Navigation.** Add project overview and settings under the workspace slug and project identifier, such as /atlas/projects/ATL, plus stable list routes by ID. Expand the selected path on load. Add search, context menus, hover actions, quick create, rename, icons, pinning and drag or non-drag ordering. Recover the saved order on failure.
- **D5. Feature placement.** Allow authorized feature enablement and ordering. Register All Work Items, Cycles, Modules, Intake, Views and Analytics as built. Allow pages and saved views to join the tree without making them lists.
- **D6. Recovery.** Add separate Archive and Trash operations. Track which hierarchy each deletion affected, validate restoration parents and preserve independent deletions. Default configurable Trash retention to 30 days. Require purge authority and run retry-safe expiry through the queue/scheduler.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend role and database feature tests. Create Atlas with identifier ATL and one list, reject a duplicate, allow ATL in another workspace and reopen a renamed link. Race opposing moves and reject a descendant or foreign parent.
- Extend browser navigation with Documentation and Development. A guest sees Documentation and necessary ancestry only. Check counts, direct IDs, a nested restriction, a move and revocation after cache use. Reload a moved list and repeat with keyboard and touch.
- Use the mail worker recovery pattern for cleanup. Check both sides of 30 days, unauthorized purge, invalid restore parent and a deleted subtree with an independently deleted child. Repeating cleanup preserves archived and unrelated work.

## Out of Scope

Workflow assignment, work item aggregation, views, planning and pages arrive in Specs 07–09, 11 and 13.

## Further Notes

Requires Specs 04 and 05. This is the first test of real project and folder inheritance. See ADRs 0004, 0005, 0016, 0017 and 0018.

Record the commands, observed results and remaining limitations on this issue before closure.
