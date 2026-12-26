# Spec 08 — Manage work items, custom fields and durable project keys

Review copy of [Grindstone #8](https://github.com/yhagus/grindstone/issues/8). GitHub tracks implementation progress.

## Problem Statement

Teams need one durable record of work even when it changes lists, projects or workflow. Different teams require different fields, and a narrow status grant must never permit an unrelated edit.

## Solution

Create and edit a work item in one list, identify it across the project by key and keep its history across moves. Let people configure the fields they need and recover drafts, conflicts and deleted work.

## User Stories

1. As a workspace manager, I want editable types and ranked priorities, so that the vocabulary matches our work.
2. As a project lead, I want to select available types and labels, so that people create appropriate items.
3. As a field manager, I want to reuse typed fields and configure defaults per list, so that teams collect the right data without database changes.
4. As a contributor, I want to see required values and clear validation errors, so that I can correct a rejected change.
5. As a viewer, I want private fields hidden even in history and action choices, so that access applies throughout an item.
6. As a member, I want unique project keys across all lists, so that I can refer to work unambiguously.
7. As a lead, I want several assignees with one optional primary assignee, so that shared responsibility has a clear lead.
8. As a contributor, I want quick creation with location defaults and templates, so that I can capture work in context.
9. As a contributor, I want to save a draft, resume it and create another item, so that I can handle interruptions and batches.
10. As a desktop user, I want to switch between side panel, modal and full page, so that I keep the same item open.
11. As a mobile user, I want full-screen details, so that I can edit on a small display.
12. As a member, I want inline saves, collapsible sections and remembered property order, so that my frequent fields stay convenient.
13. As a contributor, I want Back and reload to preserve context, so that I can resume a list or share an item link.
14. As an assigned Developer, I want to move Pending to Ready to Test, so that I can complete my handoff without general edit rights.
15. As a reviewer, I want a forbidden combined edit to fail as a whole, so that a partial update cannot advance work.
16. As a concurrent editor, I want a conflict and my unsaved input preserved, so that I can reconcile another person’s edit.
17. As a planner, I want independent sub-items at any depth, so that each part has its own owner and progress.
18. As a planner, I want named links within and across projects, so that I can record dependencies without changing parentage.
19. As a member, I want to move work between lists with the same key, so that existing references keep working.
20. As a project manager, I want to map incompatible values in bulk, so that items fit the destination workflow.
21. As a member, I want old keys to follow moves across projects, so that I can reach the current item if permitted.
22. As a reviewer, I want chronological changes with actors and prior values, so that I can understand earlier decisions.
23. As a member, I want to archive or restore a hierarchy, so that I can recover work without undoing unrelated deletions.

## Implementation Decisions

- **D1. Catalogs.** Add editable workspace types with names, icons, colors and descriptions. Seed Task, Bug, Feature, Epic, Improvement and Research. Seed ranked Urgent, High, Medium, Low and None with editable icons and colors. Preserve customization. Add project type selection and labels.
- **D2. Custom fields.** Add workspace definitions, flexible JSONB configuration, project and list activation and indexed typed values. Support text, long text, URL, email, number, currency, percentage, date, date and time, checkbox, single and multiple selection, one or multiple users and work item relationships. Validate options, defaults, required values and references. Adding a definition requires no migration.
- **D3. Identity.** Add stable work item IDs, one owning list and concurrency-safe numbering across a project. Add scoped work item operations, an All Work Items screen across accessible lists and workspace browser addresses by key such as /atlas/work-items/ATL-142. Store title, description, status, type, dates, priority, labels and assignees. Validate dates and require any primary assignee to be one of the assignees.
- **D4. Mutation.** Apply typed validation, field visibility, conditions, directed grants and current workflow requirements to the entire change. Use optimistic revisions. Commit the change, activity and pending events together. Enforce the same rules for direct, inline and bulk requests.
- **D5. Creation.** Add top-bar, list and keyboard creation, reusable templates, resumable drafts and Create another. Prefill permitted project, folder, list and applicable view properties. Recheck before creation. Connect boards, comments and selected page text as they ship.
- **D6. Details.** Provide a default desktop panel, centered modal and full page, full-screen on mobile. Keep selection and history while switching. Remember presentation and property order. Show key, title, actions, description, properties, sub-items, relationships and activity with inline autosave, conflict feedback and retained input. Add later features to these sections as delivered.
- **D7. Hierarchy and links.** Give each sub-item its own key, dates, priority, status and assignees. Reject ancestry cycles. Configure directional and bidirectional links independently. Seed Blocks / Blocked by, Relates to, Duplicates / Duplicated by and Depends on / Required by. Validate both endpoints, allow same-workspace cross-project links and hide inaccessible targets.
- **D8. Moves.** Check both locations and map incompatible statuses, types and fields before any single or bulk move. Keep the key within a project. Allocate a destination key on project change, preserve all old keys as permanent, never-recycled references and authorize against the current item. Keep history and future attachments and discussions on the stable ID.
- **D9. History and retention.** Add cursor-paged Activity History separate from audit. Record actor, time and meaningful before and after values for creation, fields, status, assignments, hierarchy, relationships and moves. Preserve historic labels, enforce current visibility and identify later automated actions. Extend Archive, Trash, restoration and authorized purge to subtrees with independent deletion boundaries.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend database and contract tests. Create concurrently in two lists, reject disabled types, invalid dates, foreign references and a lead outside the assignees. Add Blocker above Urgent, require Environment and default Reviewer in one list. Exercise every field family and reseed.
- Use the same assigned Developer in API and browser. Allow Pending → Ready to Test only when requirements pass. Reject unassigned, reverse and combined title changes with zero partial changes, activity or effects. Race two priority saves from one revision and retain the first.
- Resume a draft, create another, switch presentation, reload and use Back. Check narrow screens and hidden fields. Nest three levels, exercise Allow, Warn and Block, reject a cycle and remove a blocker without reparenting.
- Move ATL-142 within Atlas and then to another project twice. Verify all aliases, destination-only rights and preserved history. Refuse a missing bulk mapping. Restore a deleted subtree, leave a separately deleted child in Trash and check purge never recycles the key.

## Out of Scope

Six layouts, files, planning, rich discussions, pages, automation and recurrence arrive in Specs 09–14 and 17. Historical Plane data is excluded.

## Further Notes

Requires Spec 07. This is the first full enforcement of the earlier permission and workflow examples on persisted work items. See ADRs 0005–0008 and 0016–0018.

Record the commands, observed results and remaining limitations on this issue before closure.
