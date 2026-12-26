# Keep Inbox and My Work separate

A notification has its own lifecycle, while a work item follows its list's workflow. Keep [Inbox and My Work](../../GLOSSARY.md#views-and-collaboration) separate so people can clear a notification without completing work or resolving a discussion.

## Inbox

Provide All, Unread, Mentions, Replies, Assigned Comments, Assigned Work Items, Reminders, Snoozed and Archived views. Group related notifications, show unread counts, support bulk actions and link each entry to its source when available.

For example, assigning a comment on a requirements page gives the reviewer a follow-up in Inbox. The reviewer can convert the comment into a work item when the team needs to plan or track it. Archiving the notification leaves the discussion and work item unchanged.

## Delivery and reminders

Users choose delivery by event. Events include assignments, mentions, replies, status changes, approaching due dates, approval requests and updates to subscribed items. Support immediate delivery, daily digests, quiet hours and per-project overrides. Respect [current access](0004-separate-dashboard-identities-from-scoped-roles.md#inheritance-and-sharing) when showing or delivering a notification.

Inbox works entirely inside Grindstone. Email and browser push are optional delivery channels subject to the [version 1 scope](0013-keep-version-one-independent-of-external-services.md). Outgoing mail and creating work from incoming mail are separate capabilities.

The [queue/scheduler](0002-run-three-application-containers.md#deployment-boundary) handles private personal reminders. A reminder can stand alone or refer to a work item, comment or page. Setting a reminder leaves the underlying work item's due date unchanged.

## My Work

Aggregate work items across accessible projects in the selected workspace. Provide Today, Overdue, Upcoming, No due date, Created by me, Subscribed, Delegated by me and Completed views. Support List, Kanban and Calendar layouts, saved personal filters and drag-and-drop rescheduling subject to the user's permissions.
