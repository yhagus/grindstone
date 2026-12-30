# Work item and audit exports

## Work items

Open a workspace, project, folder or list and choose **Export work items** beside the filter controls. Choose CSV, XLSX or JSON, then **Create file**. The worker applies the current selection and order to all matching work items across pages. My Work and archived selections work the same way. The file has one row per item, even when the view groups one item under several headings.

The workspace permission `work_item.export` allows requesting files, reading your own history and asking for download links. It grants no access to records or fields. Owners and Admins receive it through their preset roles. A custom role can grant it separately. Private projects, restricted folders and conditional grants apply at generation. A hidden value has no entry in a JSON row and no value in a spreadsheet cell. A field with no visible values has no column at all.

Every row has `key`, `title`, `status`, `createdAt` and `updatedAt`. A visible value adds the type, priority, start or due date, estimate, review link or assignee names. Custom columns use `custom.` followed by the field key. Identifiers stand for custom choices and references. Timestamps use UTC and calendar dates use YYYY-MM-DD. CSV has a UTF-8 byte order mark. Cells that a spreadsheet could interpret as formulas are escaped in CSV and written as text in XLSX.

The API collection is `/api/v1/workspaces/{workspaceId}/work-item-exports`. POST a `format` of `csv`, `xlsx` or `json` and, optionally, the `projectId`, `folderId` or `listId`, `query`, `archived`, nested `filter`, `sorts`, `timeZone` and `myWork` of a work item query.

## Installation audit

An Administrator with `audit:export` can choose **Audit exports** under **System**. This grant covers the audit events of the whole installation, including events of other workspaces. The system administrator role holds it. Grant it only to operators entrusted with that history. A workspace role cannot grant it.

The collection is `/api/v1/audit-exports`. POST a `format` of `csv` or `json`. The file lists events newest first, including UTC times, actions, outcomes, failure codes, actor and target identifiers, request information and the details recorded with the event. Treat these files and signed links as private.

## History and downloads

A POST returns 201 and a pending export. GET on the collection lists your own unexpired exports in that scope, newest first. The latest 20 stay in history, with at most five waiting. A worker reads both rights and data in one snapshot, writes the private object and records its size and generation time. A retry can complete a pending request only once. A failed export reports `ACCESS_LOST`, `TOO_LARGE` or `GENERATION_FAILED`.

For a ready file, POST to `{collection}/{exportId}/download-link`. Download the bytes by GET on the signed URL within 60 seconds. Each new request checks the current grant. If an old file would disclose a work item or field that you can no longer see, the API returns 409 `EXPORT_OUTDATED`. Create a new file to get the remaining rows. Other people's files and expired files return 404. Previously issued links expire independently.

Set `EXPORT_TTL` to a positive duration in whole seconds (default seven days) and `EXPORT_MAX_ROWS` to 1 through 100000 (default 20000). A file over the limit fails as a whole. The storage cleanup worker removes expired files independently of link expiry. It also removes unreferenced objects after allowing time for an interrupted upload to finish. Timesheets keep their separate settings.
