# Evaluate reports with the viewer's permissions

Two people can open the same reporting dashboard and have access to different projects, folders or fields. Share the dashboard definition and calculate results using each viewer's [effective permissions](0004-separate-dashboard-identities-from-scoped-roles.md#inheritance-and-sharing). This keeps a chart or export from revealing information that the viewer cannot open directly.

## Access to results

Apply record and field restrictions before filtering, grouping, counting or exporting. For example, if Finance contains three of Velodiva's ten overdue items, a reviewer with access to the other seven sees seven in the widget, its detail view and its export. A restricted cost field must also stay out of totals and grouping choices.

Use [category behavior](0007-reuse-workflows-and-configure-status-categories.md#statuses-and-categories) for live reporting and [snapshots](0009-preserve-cycle-results-at-closure.md#closed-cycles) for closed cycles. Apply the viewer's current permissions in both cases.

## Search and filters

Open the command palette with Cmd+K or Ctrl+K. Search the current workspace for projects, folders, lists, work item keys and titles, page titles and contents, comments, members, cycles, modules and saved views. Include recent searches, settings, commands and keyboard navigation. Respect current permissions in results and recent entries.

Offer actions such as creating a work item, project or page, switching workspace or dashboard, navigating to Inbox or settings and changing the theme. Include actions for the current project or work item.

Use one filtering model for lists, saved views, My Work, reports, reporting dashboards and automation conditions. Support nested AND/OR groups over standard and custom fields. Evaluate automation conditions with the [automation identity](0012-authorize-automations-and-approvals.md), and interactive queries with the current viewer.

## Reporting dashboards

Users can arrange and resize widgets on personal, shared workspace and project dashboards. A custom report selects a measure, grouping, segment, filters, period and presentation. Support tables, bar charts, line charts, pie charts and numerical summaries. Users can save reports and add them as widgets.

| Built-in reports | Question answered |
| --- | --- |
| Burndown, burnup and scope changes | How much work remains, how much is complete and how has the commitment changed? |
| Velocity and throughput | How much work does the team deliver per cycle or period? |
| Lead time and cycle time | How long does delivery take from creation or from the start of work? |
| Aging and bottlenecks | Which items are still open, and where do they spend time? |
| Workload and time tracking | How is work divided, and how does actual effort compare with estimates? |
| Approval duration | How long do items wait for approval? |

## Exports

Export requires permission. The [queue/scheduler](0002-run-three-application-containers.md#deployment-boundary) prepares large exports and stores the files in RustFS. Keep export history and make download expiration configurable.

A file keeps what its owner could view when it was generated. Check before each download that they may still view everything in it, and ask for a new export otherwise. Generate the file with the access of its owner at that moment, not at the request.


A page is the exception. Whoever may view it downloads it directly from the API, within limits for its size and time. Nothing is stored, so there is no history and no link that could outlive the access.

| Resource | Formats |
| --- | --- |
| Work items | CSV, XLSX, JSON |
| Reports and timesheets | CSV, XLSX, PDF |
| Pages | Markdown, PDF |
| Audit logs | CSV, JSON |
