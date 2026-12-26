# Configure work items and preserve their activity history

Different teams need different information on a [work item](../../GLOSSARY.md). Give each workspace configurable work item types and custom fields from the first release. Teams can also customize priorities and relationships. These choices let teams adapt their lists while retaining a common model for assignment, navigation and history.

## Types and priorities

Seed Task, Bug, Feature, Epic, Improvement and Research as editable work item types. Each workspace can define names, icons, colors and descriptions. Each project selects its available types.

Seed Urgent, High, Medium, Low and None in that order. Teams can rename, add and reorder priorities and select their icons and colors. Use the configured rank for ordering.

## Custom fields

Define fields in the workspace and enable them for the relevant projects and lists. Support required fields, default values, filtering, sorting and [field-level permissions](0006-configurable-roles-and-workflow-transitions.md#permissions-and-conditions).

| Field family | Supported types |
| --- | --- |
| Text and contact details | Text, long text, URL, email |
| Quantities | Number, currency, percentage |
| Dates | Date, date and time |
| Choices | Single select, multi-select, checkbox |
| People and links | User, multiple users, relationship to a work item |

## Assignment and relationships

An item can have multiple assignees. At most one of those assignees can be the primary assignee.

Teams can define directional and bidirectional relationships. Seed **Blocks / Blocked by**, **Relates to**, **Duplicates / Duplicated by** and **Depends on / Required by**. Keep the [parent and sub-item hierarchy](0005-nest-folders-within-projects.md#work-item-organization) separate so editing a relationship never reparents an item.

Work items in different projects can be related within one workspace. Reject links across workspaces. A link grants no additional access. Hide details of any linked item the viewer cannot read.

## Moves between projects

Check the user's permissions in both projects and require mappings for incompatible statuses, types and custom fields. The destination project assigns a new key. Preserve comments, attachments and activity history on the same work item.

For example, when `VLD-142` moves to Nutrisee and becomes `NTR-87`, the original key permanently redirects to the item under its current key. Never reuse the old key. A user following an old link must still have access to the destination item.

## Recurring work

The [queue/scheduler](0002-run-three-application-containers.md#deployment-boundary) creates an independent work item for each occurrence. Support daily, weekly, monthly, quarterly and custom schedules. Each occurrence receives its own key, status and history. Completing Monday's server check leaves Tuesday's check independent.

## Activity history

Keep a user-facing chronological history for each work item, separate from the security audit log. Record the actor, time and meaningful change, including creation, field and status changes, assignments, comments, relationships, attachments, moves and automated actions. Identify actions taken by automations.

For example, if someone moves `VLD-42` from Development to Documentation and maps Testing to Review, the history should show both the list move and the status change. A later workflow edit must leave the earlier status information readable.
