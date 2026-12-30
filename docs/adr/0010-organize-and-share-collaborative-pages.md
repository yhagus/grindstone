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

A child page inherits from the page above it, so nothing below a private page is open to the folder. The nearest private or restricted page decides alone, as the nearest scope with an assignment does for roles. Its audience replaces the roles in both directions: a selected member needs no role in the folder, and an Admin who is not selected cannot open the page. A move keeps the choice made for a page, while an inheriting page follows its new place. When other people can view it there, or not all who could, the move needs the right to share, because it is a change of who can read. That holds for another audience as well as for another folder restriction, other roles or another project, and for a return from the Trash to another parent. Between places with the same readers, the right to edit is enough.

The owner may do everything with their page while they can open it. Others can hand out only what they hold on it, and only the owner can make it private, so that nobody takes a page away from its author. For the same reason nobody moves or restores a page to a place where its owner, or that of a page below, could not view it any more. Whoever wants to has to select the owner there first.

A deletion takes the pages below along. Like that of a [work item](0018-keep-files-private-and-deletion-recoverable.md#archives-and-trash), it needs the right and the view for each of them, or the whole request is refused without telling which one stands in the way. Otherwise the private page of somebody else would go to the Trash, where its author may be unable to restore it. The deletion of a folder or project still takes everything in it, because whoever may delete those decides about the whole place.

Control viewing, commenting, editing, sharing and deletion separately. Publishing requires both [installation-wide enablement and explicit permission](0004-separate-dashboard-identities-from-scoped-roles.md#public-sharing). Apply [access checks](0004-separate-dashboard-identities-from-scoped-roles.md#inheritance-and-sharing) to the content a viewer opens through a link or reference.

A published page keeps its visibility for members. Where a private or restricted page decides, only its owner may publish, and still needs the permission: nobody selected there was given the right to add everybody. For the same reason an audience that is chosen later closes the link until its owner publishes the page again, and the link of such a page ends with the membership of its owner. The same goes for a project that becomes private and a folder that becomes restricted after the publication, and for a move into one. Any other move changes nothing, because whoever published the page decided about the page and not about its place.

## Editing and recovery

Use a shared block editor for pages, work item descriptions and comments. Each surface offers an appropriate subset of the editor. Pages support the following capabilities.

- Slash commands, Markdown shortcuts, formatted text, headings, tables, nested lists, checklists and collapsible sections.
- Code blocks with syntax highlighting, callouts, dividers, quotations and embedded diagrams.
- Images, videos, attachments, user mentions and references to pages and work items.
- Markdown and PDF export.

Multiple authors can edit a page at once. Show participant avatars and named, colored cursors. Save automatically, reconnect after interruptions and resolve conflicting edits through the [Go API's page synchronization service](0019-synchronize-pages-through-the-go-api.md).

Keep automatic snapshots and manually named versions with configurable retention. Users can compare versions. Restoring an earlier version creates a new revision so later edits remain recoverable within the retention period.

A version holds the content as the editor reads it, in a table that refers to no synchronization data. Its retention counts from the moment when a
later version replaced it, not from its creation: what was on a page for a year can still be found shortly after somebody changed it. Whoever may view the page may read
all its versions, so private drafts belong on a private page from the start. Naming and restoring are edits. Deleting a version
needs the right to delete the page, because nobody can undo it and an edit alone never destroys history.

A restoration removes blocks, and somebody can write in them without knowing of it. Those edits become a version of their own, which gathers them for each
restoration. They do not go back on the page: whoever restored it chose its content, and the authors can compare and restore the version.

Users can create workspace and project templates from existing pages. For example, the team can use its Business Requirements document as a starting point for each feature. A page from a template is an independent copy with attachments of its own. Whoever may update the workspace or the project manages its templates, and whoever may create a page there can use them.

A page stores only the IDs of the users, pages, work items and files to which it refers. Each reader asks the API for the names, which answers with what they may see at that moment and says of the rest only that it is not available.

## Discussions

Pages and work items support threaded replies, reactions, mentions, attachments, editing, deletion, pinning, resolution and assignment. Page comments can also refer to selected text. An [assigned comment](0011-separate-inbox-from-my-work.md#inbox) appears in the recipient's Inbox and can be converted into a work item.

Whoever may comment on a page need not be able to edit it, so a discussion leaves no mark in the document. It keeps positions of the document's own replication format, which follow
the text, and beside them the words of the passage with what stands around them, because the editor writes a paragraph anew when somebody splits it. A place is only shown when it is certain:
the same words elsewhere on the page are not the passage, so what stood on one side has to be whole and the nearest word on the other side the same. Spaces and the ends of blocks do not count.
That is not enough where a similar sentence would pass for the passage once somebody deletes the passage. So the application also notes, while it knows the place, whether another place with the same words
could come to look like it. Then both sides have to be whole, and if even that would not tell them apart, only the positions count. It asks for both sides as well once it noticed that a text is gone, because a similar
one can be written later. This loses a passage now and then, for example a repeated table row that somebody splits, which is better than a discussion beside a text that it is not about.
Otherwise the discussion says that its text is gone and shows what was selected. A work item from a selection names the passage and never copies its text by itself: the readers of the two differ.
