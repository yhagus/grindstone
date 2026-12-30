# Analytics

Open **Analytics** in the workspace, choose a project and select a measure. For cycle reports, choose an active or closed cycle. Choose a row in the table or a chart label to see exactly which work items it counts. Following a link opens the work item as it is now. A carryover mark means the unfinished work also went into a later cycle.

The API accepts `POST /api/v1/workspaces/{workspace_id}/analytics` for Staff members of the workspace. Delivery measures take `projectId`, `cycleId`, and a `measure` from the table. The optional `filter` takes the same nested conditions as a work item query. The report refuses fields outside the viewer's reach, and omits records on which they cannot read every field in the filter, even for a negative condition.

## Custom reports

Choose **Work items created** to count work created on the selected dates. It starts with the last 30 days, including today. **Change dates** sets a fixed period. To keep a rolling window, leave the dates alone. Filter the work, choose **Group by** and **Segment by**, then select a presentation. Enter a name and choose **Save report**. **Saved reports** opens a personal report with fresh results. Select **New report** to start again.

The following operations live under `/api/v1/workspaces/{workspace_id}` and require a Staff identity and membership.

| Request | Result |
| --- | --- |
| `POST /analytics` | Evaluate a query. The measure `count` uses the creation date of each visible, unarchived work item outside the Trash. |
| `POST /reports` | Save a `name`, a `presentation` and a `query` with the same fields as the body of `POST /analytics`. The presentation is `table`, `bar`, `line`, `pie` or `number`. |
| `GET /reports` | List the caller's report IDs, names and presentations. Each member can save up to 100 reports per workspace. |
| `GET /reports/{report_id}` | Recheck the selection and return the summary, query and newly calculated result. A hidden field fails validation without returning the query or a previous result. |
| `DELETE /reports/{report_id}` | Delete a personal report, including one the owner can no longer run. |

For example, save a 30-day count by assignee and priority with this body for `POST /reports`.

```json
{
  "name": "March planning",
  "presentation": "table",
  "query": {
    "measure": "count",
    "from": "2025-03-01",
    "to": "2025-03-30",
    "timeZone": "Asia/Jakarta",
    "groupBy": "assignees",
    "segmentBy": "priority"
  }
}
```

Every measure accepts two different optional keys from `groupFields`. Groups and segments subdivide the measure's usual series. For each point, the supporting rows match its `label`, `segment`, `groupKey` and `breakdownKey`. The display names are `group` and `breakdown`. An empty visible field has its own group. An item with a hidden field contributes nothing, even to the empty group.

A work item contributes once per combination of visible values. With two assignees, the example counts it twice, once in each person's group. Without grouping it counts once. Workload already counts each assignment, so grouping workload by assignee keeps that count. A numerical summary uses the same total as the other presentations, including only the last day for burnup and burndown and only recorded time for effort.

## Reporting dashboards

In **Analytics**, choose **Reporting dashboards**, then **New dashboard**. Enter a name, choose the audience and add saved reports as widgets. **Only me** is the default. **Project members** shares with people who can open that project. **Workspace members** shares with all its members. The audience controls who can open the dashboard. Each widget keeps the projects and filters of its report.

Use **Edit dashboard** to change the audience, add or remove widgets or rearrange them. Drag a widget by its grip onto another widget, or use **Move earlier** and **Move later**. The width button switches between one and two columns. You can click or tap these controls, or focus them with Tab and press Enter or Space. Choose **Save dashboard** to keep the layout. On a narrow screen the widgets stack in the same order. Reopen the dashboard from the list or share its address with another member of the audience.

Only the creator can edit or delete a dashboard. Each widget copies a report definition when added, so deleting the saved report leaves existing widgets intact. A dashboard shares its name and layout. Every reader gets their own totals, groupings and supporting rows, calculated together with current permissions. A widget that needs a hidden field shows **Report unavailable**. Its response leaves the widget name blank and omits the result. No dashboard response includes the owner's query, filter operands or saved report ID.

These operations use the same workspace prefix as saved reports.

| Request | Result |
| --- | --- |
| `GET /reporting-dashboards` | List the caller's personal dashboards and the shared dashboards they can open. |
| `POST /reporting-dashboards` | Create a dashboard with a `name`, a `scope` of `personal`, `workspace` or `project`, and up to 12 ordered `widgets`. Only project dashboards require and accept `projectId`. A member can own up to 100 dashboards per workspace. |
| `GET /reporting-dashboards/{dashboard_id}` | Return the dashboard summary with `canEdit` and `revision`, plus the widgets, their widths and the reader's fresh results. A dashboard outside the caller's reach returns 404. |
| `PUT /reporting-dashboards/{dashboard_id}` | Send the full layout and audience with the last read `revision`. A stale edit returns 409 `DASHBOARD_CHANGED`. |
| `DELETE /reporting-dashboards/{dashboard_id}` | Remove the dashboard and its widgets. The creator's saved reports stay available. |

Each entry in `widgets` has a `width` of 1 or 2. Specify `reportId` for a new copy or `widgetId` to keep an existing widget of that dashboard. Reordering and resizing keep the widget ID. Leaving a widget out removes it.

## Download or schedule a report

Choose **Export report** on a saved report or a dashboard widget to download CSV, XLSX or PDF, or set a daily or weekly schedule. The dialog shows your files for that source. See [reports and schedules](file-exports.md#reports-and-schedules) for permissions, history, retention and the API.

## Cycle reports

| Measure | What the number means |
| --- | --- |
| `burndown` | Open work in the cycle at the end of each day. Cancelled work leaves the count. The total is the last day's count. |
| `burnup` | Completed work still in scope at the end of each day. Reopening an item reduces the count. The total is the last day's count. |
| `scope_changes` | Arrivals and departures after the cycle started. An item that left and returned counts once in each direction. Carryover leaves the original membership intact. |
| `velocity` | Completed items in scope at the end of the selected window, for this cycle. |
| `throughput` | Items delivered during the window, by the day they last became completed. An item must still be complete and in scope at the end. |

Dates follow the account time zone, otherwise the device's `timeZone`, with UTC as the fallback. Both `from` and `to` are inclusive calendar dates in YYYY-MM-DD form. With neither, the report starts on the day the cycle actually started and ends today or at closure, up to the last 366 days. A window extending past closure stops there. A point and its supporting rows share the same `label` and `segment`. The same item may contribute to several daily points.

An active cycle uses today's status category rules. Closing it records the effects of the dated status changes under the rules at that moment. Existing cycles closed before migration 00051 have only their final effects. Their final counts remain available, but earlier daily status counts cannot be reconstructed. The report uses the original commitments and scope changes, and checks current permissions on every read, including after a move, a deletion or a loss of access. Filters on title, assignees and status effect use the recorded values. Other filter fields use their current values.

## Time to completion and open work

These measures use the same endpoint and filters. Omit `cycleId` and use `projectId` to limit the report to one project. The default window covers 30 local dates through today. The observation ends at the next local midnight after `to`, or now if earlier. Only work items the viewer can still open outside the archive and Trash contribute. The report applies current category rules to the dated status history.

| Measure | What the number means |
| --- | --- |
| `lead_time` | Elapsed time from creation to completion, by completion day. |
| `cycle_time` | Elapsed time from the first transition into work in progress to completion, by completion day. An item completed directly has no cycle time. |
| `aging` | Age since creation of items still open at the end of the period, by creation day. This includes time before the period and any time closed before reopening. |
| `bottlenecks` | Time spent during the period in each open status, by status name, for items still open at the end. Repeated visits count together. Time completed or cancelled is excluded. |

Lead and cycle time count the latest completion in the window if the item remains complete at the end. A planned start date has no effect. For example, an item created on 1 January, started on 3 January and finished on 6 January at the same UTC clock time takes five days from creation and three from start.

Each measure returns elapsed seconds. A bar sums its detail rows and the total sums the bars. Analytics shows each full 24 hours as a day. Actual elapsed time accounts for clock changes in the viewer's time zone.

## Team reports

Use the same local dates, nested filters and project selection as for time to completion. Choose a bar to see the work items behind it.

- **Workload by assignee** (`workload`) counts work still open at the end and work completed during the period. It omits cancellations. The report uses current assignments and the status history up to the end of the period. A shared item counts once per assignee. An unassigned item counts once under **Unassigned**. An item whose assignees you cannot see contributes nothing. The total counts assignments, so a shared item and an unassigned item can make three assignments. The API returns the name as `label` and the person ID as `segment`, both empty for unassigned work.
- **Actual vs estimated time** (`effort`) totals visible recorded seconds within the period. It shows a separate estimate for the same work, counting the current estimate once per work item with visible time. One estimated day is eight hours. The chart uses hours even for longer estimates. A missing or hidden estimate contributes nothing. The API labels points with the project identifier. The `actual` and `estimated` segments are separate comparisons. When tracking is off, `tracking_disabled` replaces `actual` and still includes earlier entries. The zero-valued segments `estimation_disabled` and `incompatible` explain why the chart cannot show an estimate. Points, sizes and custom scales are incompatible with time.
- **Approval duration** (`approval_duration`) groups elapsed seconds by step number, starting at one, and by decision (`approved` or `rejected`). Each submission starts a new clock. The first step starts at submission and each later one starts when the previous one passes. Parallel reviews end when the threshold is met or a reviewer rejects. A step counts in full if its deciding vote falls in the period. Pending steps contribute nothing. For example, if two parallel reviewers approve after one hour and three hours, then a third approves four hours later, the total is seven hours.
