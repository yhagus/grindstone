# Organize and share collaborative pages

Teams need to organize documents alongside project work and control who can read individual documents. Pages can sit in the [project folder tree](0005-nest-folders-within-projects.md) or under other pages, with no fixed nesting depth. A permanent link continues to identify the page when users reorder it or move it to a new parent.

For example, Velodiva's Documentation folder can contain a Business Requirements page with Authentication and Payment as child pages. The sidebar supports drag-and-drop ordering, and breadcrumbs show the current location.

## Visibility and actions

| Visibility | Audience |
| --- | --- |
| Inherited | People with access through the containing folder or project |
| Private | The page owner alone |
| Restricted | People explicitly selected for the page |
| Published | Readers with the public link, after an authorized user publishes the page |

Control viewing, commenting, editing, sharing and deletion separately. Publishing requires both [installation-wide enablement and explicit permission](0004-separate-dashboard-identities-from-scoped-roles.md#public-sharing). Apply [access checks](0004-separate-dashboard-identities-from-scoped-roles.md#inheritance-and-sharing) to the content a viewer opens through a link or reference.

## Editing and recovery

Use a shared block editor for pages, work item descriptions and comments. Each surface offers an appropriate subset of the editor. Pages support the following capabilities.

- Slash commands, Markdown shortcuts, formatted text, headings, tables, nested lists, checklists and collapsible sections.
- Code blocks with syntax highlighting, callouts, dividers, quotations and embedded diagrams.
- Images, videos, attachments, user mentions and references to pages and work items.
- Markdown and PDF export.

Multiple authors can edit a page at once. Show participant avatars and named, colored cursors. Save automatically, reconnect after interruptions and resolve conflicting edits through the [Go API's page synchronization service](0019-synchronize-pages-through-the-go-api.md).

Keep automatic snapshots and manually named versions with configurable retention. Users can compare versions. Restoring an earlier version creates a new revision so later edits remain recoverable within the retention period.

Users can create workspace and project templates from existing pages. For example, the team can use its Business Requirements document as a starting point for each feature.

## Discussions

Pages and work items support threaded replies, reactions, mentions, attachments, editing, deletion, pinning, resolution and assignment. Page comments can also refer to selected text. An [assigned comment](0011-separate-inbox-from-my-work.md#inbox) appears in the recipient's Inbox and can be converted into a work item.
