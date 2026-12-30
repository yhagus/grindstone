# Analytics

Open **Analytics** in the workspace, choose a project and an active or closed cycle, then select a measure. Choose a bar to see exactly which work items it counts. Following a link opens the work item as it is now. A carryover mark means the unfinished work also went into a later cycle.

The API accepts `POST /api/v1/workspaces/{workspace_id}/analytics` for Staff members of the workspace. Delivery measures take `projectId`, `cycleId`, and a `measure` from the table. The optional `filter` takes the same nested conditions as a work item query. The report refuses fields outside the viewer's reach, and omits records on which they cannot read every field in the filter, even for a negative condition.

| Measure | What the number means |
| --- | --- |
| `burndown` | Open work in the cycle at the end of each day. Cancelled work leaves the count. The total is the last day's count. |
| `burnup` | Completed work still in scope at the end of each day. Reopening an item reduces the count. The total is the last day's count. |
| `scope_changes` | Arrivals and departures after the cycle started. An item that left and returned counts once in each direction. Carryover leaves the original membership intact. |
| `velocity` | Completed items in scope at the end of the selected window, for this cycle. |
| `throughput` | Items delivered during the window, by the day they last became completed. An item must still be complete and in scope at the end. |

Dates follow the account time zone, otherwise the device's `timeZone`, with UTC as the fallback. Both `from` and `to` are inclusive calendar dates in YYYY-MM-DD form. With neither, the report starts on the day the cycle actually started and ends today or at closure, up to the last 366 days. A window extending past closure stops there. A point and its supporting rows share the same `label` and `segment`. The same item may contribute to several daily points.

An active cycle uses today's status category rules. Closing it records the effects of the dated status changes under the rules at that moment. Existing cycles closed before migration 00051 have only their final effects. Their final counts remain available, but earlier daily status counts cannot be reconstructed. The report uses the original commitments and scope changes, and checks current permissions on every read, including after a move, a deletion or a loss of access. Filters on title, assignees and status effect use the recorded values. Other filter fields use their current values.
