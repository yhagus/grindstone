# Use one responsive interface for project work

Teams moving from Plane need familiar work item navigation and room for a deeper [project tree](0005-nest-folders-within-projects.md). Use one collapsible sidebar, a compact top bar and a full-width work area. Keep list membership, saved views and personal display preferences separate so changing how someone works leaves shared project structure intact.

## Staff navigation

The top bar contains the workspace switcher, [search and commands](0014-evaluate-reports-with-viewer-permissions.md#search-and-filters), Create, notifications and the user menu. The sidebar includes Home, Inbox, My Work, Planner, Dashboards, Analytics, Favorites, Projects and Settings. The Dashboards entry opens [reporting dashboards](0014-evaluate-reports-with-viewer-permissions.md#reporting-dashboards). The [identity switcher](0003-share-one-frontend-and-sign-in.md#dashboard-access) switches between Staff and Administrator.

Expanding a project reveals Overview, All Work Items, Cycles, Modules, Intake, Views and Analytics alongside its folders, lists and pages. Projects can enable, disable and reorder features. Users can hide or reorder sections for themselves. Hiding a section leaves access permissions unchanged.

For example, opening **VNT IT Development Team → Velodiva → Documentation → Business Requirements** reveals the selected page in the tree. Breadcrumbs show the path. Remember the user's sidebar width, collapsed state, expanded branches and section preferences per workspace.

Support sidebar search, drag-and-drop ordering, inline renaming, context menus, hover actions, quick creation, favorites, pinning and custom project and folder icons.

## Lists and views

Every list supports six [view layouts](../../GLOSSARY.md#views-and-collaboration). Each saved tab has its own filters, grouping, sorting and visible properties. For example, Backend can have two Board tabs, one grouped by status and one by assignee, over the same work items.

| Layout | Primary use |
| --- | --- |
| List | Scan compact groups of work items |
| Board | Move cards through a workflow |
| Calendar | Schedule work by date |
| Spreadsheet | Edit fields across rows and columns |
| Gantt | Plan dependencies and schedules |
| Timeline | Plan resource allocation and delivery periods |

## Work item details and creation

Open details in a side panel by default on desktop. Users can switch between the panel, a centered modal and a full page while the same item stays open. Remember the preferred presentation.

Show the key, title and actions above the description, sub-items, relationships, attachments, activity and comments. The properties area includes status, priority, assignees, start and due dates, estimate, time tracked, cycle, modules, labels and custom fields. Support inline editing, automatic saves, collapsible sections, configurable property order and immediate feedback about [permissions](0006-configurable-roles-and-workflow-transitions.md#permissions-and-conditions).

Open creation from the top bar, a keyboard shortcut, a list or board, selected page text, a comment or a template. Prefill the current project, folder, list and applicable view properties where possible. Offer Save as draft and Create another.

## Appearance and language

Use Inter, Lucide icons, the existing shadcn-vue and Reka UI components, and Tailwind CSS. Use neutral surfaces, a configurable indigo accent by default, subtle one-pixel borders, small to medium corner radii, minimal shadows for floating surfaces and short functional transitions.

Synchronize personal preferences across devices. Include light, dark and system themes, accent color, font size, compact, standard and comfortable density, sidebar appearance, reduced motion, date and time formats, first day of the week, time zone and language.

Version 1 includes English and Bahasa Indonesia. Translate interface strings, validation messages, system notifications and email templates. Preserve user-authored content in its original language.

## Keyboard and mobile access

Shortcuts follow the active view and selection. Leave text entry and editor formatting shortcuts available while editing. Users can disable single-key shortcuts.

| Keys | Action |
| --- | --- |
| Cmd/Ctrl + K | Open search and commands |
| C or P | Create a work item or page, respectively |
| S or A | Change status or assign the selected item, respectively |
| / | Search the current view |
| J or K | Move to the next or previous item |
| Enter or Esc | Open the selected item or dismiss the current panel or modal |
| Cmd/Ctrl + B | Toggle the sidebar outside editors |
| ? | Show shortcut help |

On mobile browsers, use a navigation drawer, bottom navigation for frequent destinations, full-screen work item details and touch-friendly controls. Adapt lists, boards and the page editor to small screens. Provide alternatives to every drag-and-drop action. Native mobile apps are outside version 1.
