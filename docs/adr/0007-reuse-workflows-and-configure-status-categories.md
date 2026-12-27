# Reuse workflows and configure status categories

Teams can share a workflow across projects while using a different process for a particular list. Define workflows in the workspace, choose a default for each project and let a list override that default with another workflow from the same workspace.

A list without an override follows its project, also after the default changes. An override stays until somebody clears it. Whoever can open a list can see its effective workflow. A workflow cannot be deleted while a project or list uses it, including those in the Trash.

## Statuses and categories

Each workspace maintains one catalog of editable [status categories](../../GLOSSARY.md) shared across its workflows. Each status belongs to one category. Teams can create and rename categories, choose names and colors for statuses and control their display order. A status keeps its identity when any of these change, so permissions and history that refer to it stay valid. A category cannot be deleted while a status belongs to it.

Reports use category behavior independently of the display name. At most one of `is_started`, `is_completed` and `is_cancelled` can be true. All three can be false for work that has yet to start.

Creating a workspace adds five optional starting categories. The [seed command](../../cmd/seed/main.go) adds them once to workspaces that never received them. They are editable records with no reserved names or fixed enumeration. Running the seed command again must preserve customizations, including a deletion.

| Seeded category | Example statuses | Initial behavior |
| --- | --- | --- |
| Backlog | Proposed, Ideas | All flags off |
| Unstarted | Pending, Ready | All flags off |
| Started | Developing, Testing, Reviewing | `is_started` counts work in progress |
| Completed | Done, Released, Approved | `is_completed` counts successful completion |
| Cancelled | Duplicate, Won't Fix | `is_cancelled` excludes work from completion targets |

For example, a team can create a **Verification** category for Testing and Reviewing and enable `is_started`. Reports can show Verification separately while counting both statuses as work in progress. [Transition grants](0006-configurable-roles-and-workflow-transitions.md#status-changes) refer to statuses, so a category label cannot grant permission to change a work item.

Category changes apply to current and future reporting. [Closed cycle reports](0009-preserve-cycle-results-at-closure.md#closed-cycles) retain the results recorded at closure.

## Transition requirements

The caller needs permission for the transition, and the work item must satisfy its configured requirements. A workflow can require standard or custom field values, a relationship, completion of all sub-items or a [formal approval](0012-authorize-automations-and-approvals.md#approvals). For example, moving to Ready to Test can require a QA engineer, acceptance criteria and a review link entered by the developer. Grindstone can check that the link is present without contacting a repository host.

Anyone who can see a workflow or one of its lists can check a transition against temporary data. The check explains every missing requirement and stores nothing. It is no permit: a submission is decided again from the stored work item, the current workflow and the current [grants](0006-configurable-roles-and-workflow-transitions.md#status-changes). A requirement about a field that the reader may not view shows only that some field is required. The check ignores a value they send for it, while a submission judges the stored one.

When a parent enters a status whose category counts as completed, each workflow chooses how to handle unfinished sub-items. The default is **Warn**. An explicit requirement that all sub-items be complete always blocks the transition until satisfied, under every setting and after any confirmation. A sub-item is finished when its status counts as completed or cancelled. Moving between two completed statuses does not ask again.

| Setting | Effect when sub-items remain unfinished |
| --- | --- |
| Allow | Proceed if the other requirements are met. |
| Warn | Show the unfinished work and ask the user to confirm before proceeding. |
| Block | Keep the parent in its current status until all sub-items are finished. |

## Changes and moves

Before retiring an in-use status, show the affected work items, transitions, automations, lists and projects. Name only what the reader can open and count the rest, including what is in the Trash. Require a replacement from the same workflow for the affected items. The transitions of the retired status end with their grants. The replacement gains neither, so a mapping never authorizes an action. Preserve the original status information in each item's [activity history](0008-configure-work-items-and-preserve-activity.md#activity-history).

Choosing another workflow for a project or list works the same way: each status with work items that the new workflow lacks needs a replacement there. Items in lists with an override stay as they are when the default changes. Items in the Trash are mapped too, because they can return.

A replacement must have the same reporting effect as the status it replaces: not started, in progress, completed or cancelled. Otherwise somebody who may only choose a workflow for a project or list could complete work without holding the transition. For example, a Member who maps Pending to Done is refused and no item changes, while Developing to Reviewing succeeds because both count as in progress. The rule covers retirement, another workflow and moves between lists or projects. It applies to each status that items use, including those in the Trash.

Whoever holds `workflow.manage` in the whole workspace may map a status across effects. They already decide which statuses exist and how each counts, so the rule would only send them the long way round. A preview offers everyone the replacements that they may choose.

The change applies to what the preview showed. If a project, list, work item, transition or grant changed since, the server refuses it and asks for another look.

When moving an item between lists in one project, check destination permissions and the receiving list's workflow. If the current status is unavailable there, require the user to select a valid destination status with the same effect, unless they may map across effects. For a bulk move, let the user map each incompatible source status to a destination status. Keep each item's key and activity history.

Moving between projects also requires [a new key and checks in both projects](0008-configure-work-items-and-preserve-activity.md#moves-between-projects).
