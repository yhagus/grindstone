# Nest folders within projects

Each [project](../../GLOSSARY.md) can organize content in a tree of folders. Staff navigate the tree in the project sidebar. Folders can contain subfolders, pages, lists and saved views, while cycles and modules span lists at project level.

A folder belongs to one project and has either the project root or another folder in that project as its parent. There is no fixed nesting depth. A folder cannot be its own ancestor, including after a move.

In the supplied example, **VNT IT Development Team** is the workspace, **Velodiva** is the project and **Documentation** is a folder in Velodiva. The documents under Documentation are [pages that can have their own child pages](0010-organize-and-share-collaborative-pages.md).

## Work item organization

Every project starts with a default list. Lists can live at the project root or in folders. Each work item belongs to one list. The project's Work Items screen aggregates accessible items across lists, subject to [folder restrictions](0004-separate-dashboard-identities-from-scoped-roles.md#inheritance-and-sharing).

The [Staff interface](0016-use-one-responsive-interface-for-project-work.md#lists-and-views) presents saved views as tabs. A list holds the work items. Each tab controls how the user sees them.

The project allocates work item numbers across all its lists. Moving `VLD-42` from Backend to QA within Velodiva preserves the key and [activity history](0008-configure-work-items-and-preserve-activity.md#activity-history), even when the move requires a [destination status](0007-reuse-workflows-and-configure-status-categories.md#changes-and-moves). A saved view selects existing items, so the same item can appear in several views without being copied.

Parent and child work items form a separate hierarchy within the project, across its lists and with no fixed depth. Every sub-item has its own project-wide key, assignees, status, priority and dates.
