# Analytics

Open **Analytics** in the workspace, choose a project and select a measure. For cycle reports, choose an active or closed cycle. Choose a bar to see exactly which work items it counts. Following a link opens the work item as it is now. A carryover mark means the unfinished work also went into a later cycle.

The API accepts `POST /api/v1/workspaces/{workspace_id}/analytics` for Staff members of the workspace. Delivery measures take `projectId`, `cycleId`, and a `measure` from the table. The optional `filter` takes the same nested conditions as a work item query. The report refuses fields outside the viewer's reach, and omits records on which they cannot read every field in the filter, even for a negative condition.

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
