# Keep files private and deletion recoverable

Keep file metadata in PostgreSQL and private object contents in RustFS. The API authorizes each upload and download. The browser transfers bytes directly using short-lived signed URLs, keeping storage credentials on the server.

## File transfers

Enforce configurable file limits and storage quotas. Issue an upload authorization for the intended object, verify the stored object on confirmation and record the completed upload. Clean up abandoned uploads and orphaned objects through the [queue/scheduler](0002-run-three-application-containers.md#background-processing).

Check access on each request for a signed download URL. Revocation immediately prevents issuing new links. Previously issued download URLs expire within 60 seconds of issue. A transfer already under way may finish. Apply the same limit to [generated exports](0014-evaluate-reports-with-viewer-permissions.md#exports), independently of how long the file is retained.

## Archives and Trash

Archiving sets work aside for reference. Deleting a recoverable record moves it to [Trash](../../GLOSSARY.md#views-and-collaboration) for a configurable retention period, initially 30 days. Support restoration of an individual record or a deleted hierarchy.

Require explicit permission for manual permanent deletion. Schedule cleanup after retention expires. Preserve historical activity, unrelated records and the files needed to restore retained content. For example, deleting a project folder must leave attachments recoverable while its work items remain in Trash.
