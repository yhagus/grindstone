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

Check the user's permissions in both projects and require mappings for incompatible statuses, types and custom fields. A status keeps its [effect](0007-reuse-workflows-and-configure-status-categories.md#changes-and-moves). The destination project assigns a new key. Preserve comments, attachments and activity history on the same work item.

For example, when `VLD-142` moves to Nutrisee and becomes `NTR-87`, the original key permanently redirects to the item under its current key. Never reuse the old key. A user following an old link must still have access to the destination item.

A work item that returns to a project takes its former key there again. That key can belong to nobody else, so when `NTR-87` goes back to Velodiva it is `VLD-142` once more, and `NTR-87` still leads to it. A second key in the same project would only give it one more name.

Sub-items at every depth come along and stay nested, because a hierarchy never spans projects. The moved item becomes top-level. A sub-item that the user may not view stops the move, so that nobody moves work without knowing it. Sub-items in the Trash stay in their project and lose their parent.

A move can take something away: labels of the former project, assignees without access to the new place, and values in custom fields that it does not use. The user sees these before the move and has to accept them. Of fields they may not view they learn only how many lose something. The history keeps every value with its name. Moving a selection succeeds or fails as a whole.

## Recurring work

The [queue/scheduler](0002-run-three-application-containers.md#deployment-boundary) creates an independent work item for each occurrence. Support daily, weekly, monthly, quarterly and custom schedules. Each occurrence receives its own key, status and history. Completing Monday's server check leaves Tuesday's check independent.

A schedule acts with the access of whoever last saved or resumed it, so nobody can create work through the rights of somebody else. They need every right for its work items when they save it. Its dates count in a time zone that somebody chose, not in that of a person or the server. A pause leaves out what would have been due, and an edit changes only what is still to come.

Everything is checked again when a date is due, because access, fields and workflows change after the schedule is saved. When something is wrong, there is no work item with half of the values. The occurrence records why, and the schedule goes on. Whoever manages it can repair the cause and try that date again, still with the access of the responsible person. The date has one record, so a repeated attempt or a second worker cannot create another work item. After a downtime every missed date gets its work item, because a check that nobody made should stay visible.

The work item keeps the name and the date of its schedule, for everybody who may view it.

## Activity history

Keep a user-facing chronological history for each work item, separate from the security audit log. Record the actor, time and meaningful change, including creation, field and status changes, assignments, comments, relationships, attachments, moves and automated actions. Identify actions taken by automations.

For example, if someone moves `VLD-42` from Development to Documentation and maps Testing to Review, the history should show both the list move and the status change. A later workflow edit must leave the earlier status information readable.

An entry records a custom field by its ID and its key, because the key of a deleted field can go to a new one. A right to view one field opens only entries of the field that has the key now. What a deleted field held stays readable for those who may view every field, and for nobody else.
