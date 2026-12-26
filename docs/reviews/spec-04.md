# Spec 04 — Enforce scoped, configurable permissions

Review copy of [Grindstone #4](https://github.com/yhagus/grindstone/issues/4). GitHub tracks implementation progress.

## Problem Statement

A Developer may change an assigned item's status in one project and review work elsewhere. Combining every role on an account or replacing them all at once can expose private work and remove unrelated access.

## Solution

Let teams define reusable roles and see exactly which actions a person can take on a resource. Apply the same rules to lists, individual changes, background work and delegated grants.

## User Stories

1. As a workspace manager, I want editable Owner, Admin, Member and Guest presets, so that I can start from useful defaults.
2. As a role manager, I want to create, rename and duplicate roles locally, so that our Developer role can differ from another workspace’s.
3. As a role manager, I want to search permission groups and select actions in bulk, so that I can manage a large catalog.
4. As a member, I want my role change limited to the intended identity and scope, so that I keep unrelated grants.
5. As a Workspace Owner, I want ordinary permissions separate from ownership, so that renaming a role cannot transfer control.
6. As a Developer who also performs QA, I want the union of both local roles, so that one unchecked box cannot erase another grant.
7. As a project manager, I want a narrower local assignment to replace inherited rights, so that I can limit a contributor to a single action.
8. As a folder manager, I want a restricted folder to stop inheritance, so that only explicit access reaches the branch.
9. As a guest, I want only the ancestry needed to reach shared work, so that private siblings stay hidden.
10. As a role manager, I want to grant an action on all accessible items, created items or assigned items, so that I can match duties to responsibility.
11. As a contributor, I want a transition grant independent of title editing, so that I can advance work without rewriting it.
12. As a viewer, I want hidden fields excluded from queries and totals, so that indirect results respect the same restrictions.
13. As a role manager, I want to preview effective permissions for a person and resource, so that I can explain access before changing it.
14. As a workspace manager, I want delegation capped by the grantor’s own scope and conditions, so that cloning, invitations and bulk edits cannot broaden access.
15. As a member, I want access changes to apply immediately, so that old cached decisions cannot expose work.

## Implementation Decisions

- **D1. Catalog.** Extend the current role, permission and user_roles model with workspace catalogs, active identity, scope and per-grant conditions. Replace assignments only at the addressed scope for that identity. Keep installation seeding separate from project permissions.
- **D2. Presets.** Explicitly seed editable Owner, Admin, Member and Guest without overwriting customizations. Folder Admin, Member and Guest start with view and comment. Admin and Member can also create and edit items and create pages and subfolders. Only Admin among those three starts with access management and folder deletion. Names confer no powers.
- **D3. Resolution.** Keep the declared operation policy as the first check. Add one Go evaluator for identity, membership, resource and action. Apply it to protected workspace role and membership operations immediately. Walk containing folder, ancestors, project and workspace. Use the first scope with assignments, combine its grants and stop after checking a restricted folder. Deny absent authority.
- **D4. Conditions.** Keep All accessible items, Created by me and Assigned to me attached to individual grants. Accept any matching grant for the action. Separate fields, relationships, sub-items and directed transitions. Recheck every part of a change before committing activity or pending events.
- **D5. Queries.** Apply record and field access before filtering, sorting, counting or returning results. Limit ancestor data to navigation. Expose the same checks to jobs, live connections and exports as they arrive. Invalidate affected decisions immediately after identity, membership or grant changes.
- **D6. Delegation.** Check the full effect of creation, edits to shared roles, duplication, assignment and invitations against the grantor’s effective scope and conditions. Reject broader grants atomically, including bulk selections.
- **D7. Editor.** Add versioned role operations and a workspace editor with group search, duplication, select-all and a user/resource preview using the same evaluator. Group actions by workspace, project, folder, list, work item, cycle, module, page, comment, attachment, analytics, membership, workflow, integration and settings as available.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend the role, seed and contract suites. Customize Developer differently in two workspaces and reseed. Change one assignment and check all other grants, ownership and the installation boundary.
- Use disposable project, folder and item data behind public preview and protected operations. Exercise creator-only, assignee-only, both and neither. Combine Developer and QA, narrow the nearer scope and stop at a restriction. Expect seven of ten visible and no hidden-field sort or count disclosure.
- In the browser compare preview with actual access, warm the cache and revoke. Reject broader grants by clone, group, shared edit and invitation. Check zero successful changes or downstream effects after denial. Repeat on real projects in 06 and items in 08.

## Out of Scope

Project tree construction, workflow design and work item operations belong to Specs 06–08. No permanent test-only operation is exposed to users.

## Further Notes

Requires Spec 03. The current profile combines grants and assignment replacement clears a whole user. Both behaviors must change. See ADRs 0004, 0006 and 0017.

Record the commands, observed results and remaining limitations on this issue before closure.
