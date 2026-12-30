# Work item, report and audit exports

## Work items

Open a workspace, project, folder or list and choose **Export work items** beside the filter controls. Choose CSV, XLSX or JSON, then **Create file**. The worker applies the current selection and order to all matching work items across pages. My Work and archived selections work the same way. The file has one row per item, even when the view groups one item under several headings.

The workspace permission `work_item.export` allows requesting files, reading your own history and asking for download links. It grants no access to records or fields. Owners and Admins receive it through their preset roles. A custom role can grant it separately. Private projects, restricted folders and conditional grants apply at generation. A hidden value has no entry in a JSON row and no value in a spreadsheet cell. A field with no visible values has no column at all.

Every row has `key`, `title`, `status`, `createdAt` and `updatedAt`. A visible value adds the type, priority, start or due date, estimate, review link or assignee names. Custom columns use `custom.` followed by the field key. Identifiers stand for custom choices and references. Timestamps use UTC and calendar dates use YYYY-MM-DD. CSV has a UTF-8 byte order mark. Cells that a spreadsheet could interpret as formulas are escaped in CSV and written as text in XLSX.

The API collection is `/api/v1/workspaces/{workspaceId}/work-item-exports`. POST a `format` of `csv`, `xlsx` or `json` and, optionally, the `projectId`, `folderId` or `listId`, `query`, `archived`, nested `filter`, `sorts`, `timeZone` and `myWork` of a work item query.

## Reports and schedules

Open a saved report in **Analytics** or a visible widget in **Reporting dashboards**, then choose **Export report**. Choose CSV, XLSX or PDF. **Once** creates a file now. **Daily** and **Weekly** create a schedule at a local time you choose. The dialog shows your schedules and recent files for that source. You can pause, resume or delete a schedule. A change to future runs leaves files already requested in your history.

The workspace permission `work_item.export` applies to both work items and reports. A schedule runs as its owner. Sharing a widget never borrows the dashboard creator's access. A worker evaluates the report with current rights, including access to fields used for filtering or grouping and to other people's time. The file includes the report name, measure, dates, unit, total, summary and supporting rows. Durations are in seconds. The file omits the private query and its operands. Report files use the [timesheet writers](api.md#timesheets), including their spreadsheet and PDF text handling.

The paths below follow `/api/v1/workspaces/{workspaceId}`. Specify a private `reportId` or both `dashboardId` and `widgetId` for a widget. A format is `csv`, `xlsx` or `pdf`.

| Request | Result |
| --- | --- |
| `POST /report-exports` | Queue a `format` for the selected source. |
| `GET /report-exports` | Your report files across this workspace, with source IDs and a `scheduleId` for scheduled files. |
| `POST /report-exports/{exportId}/download-link` | A new signed link after a fresh access check. |
| `POST /report-schedules` | Supply a source, `format`, `frequency` of `daily` or `weekly`, and `timeOfDay` in HH:MM. Only weekly schedules take a required lowercase `weekday` such as `monday`. |
| `GET /report-schedules` | Your schedules in `schedules`, each with its time zone, `paused` state and, while running, `nextAt`. |
| `PATCH /report-schedules/{scheduleId}` | Set `paused` to true to pause or false to resume from the next occurrence. |
| `DELETE /report-schedules/{scheduleId}` | Stop future exports. |

Up to 20 schedules per person and workspace use the account time zone at creation, otherwise the supplied device `timeZone`, then UTC. Each worker looks for due schedules every `RECURRENCE_DISPATCH_INTERVAL`. After downtime one run covers the missed dates. Advancing the schedule, creating its history entry and queuing generation commit together. Workers retry that same request. Loss of export permission pauses a due schedule. A run that loses source access fails with `ACCESS_LOST` and pauses its schedule. Removing a report, dashboard or widget removes the schedules that name it. Moving or resizing a widget leaves them in place.

Before signing each link the server checks the source and evaluates the report again with current permissions. It uses the original generation time for relative dates and elapsed time. It compares a fingerprint of the result, including the identities behind its rows and groups. If rights or edits change the result, the link request returns 409 `EXPORT_OUTDATED`. Create a fresh file to see current data. The row limit applies separately to the summary and details.

[Timesheets](api.md#timesheets) still use `timesheet.export` and their own CSV, XLSX and PDF history. A person with `page.view` downloads Markdown or PDF directly from `GET /pages/{pageId}/export?format=markdown` or `?format=pdf`. Pages have no stored export or signed link.

## Installation audit

An Administrator with `audit:export` can choose **Audit exports** under **System**. This grant covers the audit events of the whole installation, including events of other workspaces. The system administrator role holds it. Grant it only to operators entrusted with that history. A workspace role cannot grant it.

The collection is `/api/v1/audit-exports`. POST a `format` of `csv` or `json`. The file lists events newest first, including UTC times, actions, outcomes, failure codes, actor and target identifiers, request information and the details recorded with the event. Treat these files and signed links as private.

## History and downloads

A POST returns 201 and a pending export. GET on the collection lists your own unexpired exports in that scope, newest first. The latest 20 stay in history, with at most five waiting. A worker reads both rights and data in one snapshot, writes the private object and records its size and generation time. A retry can complete a pending request only once. A failed export reports `ACCESS_LOST`, `TOO_LARGE` or `GENERATION_FAILED`.

For a ready file, POST to `{collection}/{exportId}/download-link`. Download the bytes by GET on the signed URL within 60 seconds. Each new request checks the current grant. If an old file would disclose a work item or field that you can no longer see, the API returns 409 `EXPORT_OUTDATED`. Create a new file to get the remaining rows. Other people's files and expired files return 404. Previously issued links expire independently.

Set `EXPORT_TTL` to a positive duration in whole seconds (default seven days) and `EXPORT_MAX_ROWS` to 1 through 100000 (default 20000). A file over the limit fails as a whole. The storage cleanup worker removes expired files independently of link expiry. It also removes unreferenced objects after allowing time for an interrupted upload to finish. Timesheets keep their separate settings.
