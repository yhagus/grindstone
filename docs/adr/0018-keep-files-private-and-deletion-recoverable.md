# Keep files private and deletion recoverable

Keep file metadata in PostgreSQL and private object contents in RustFS. The API authorizes each upload and download. The browser transfers bytes directly using short-lived signed URLs, keeping storage credentials on the server.

## File transfers

Enforce configurable file limits and storage quotas. Issue an upload authorization for the intended object, verify the stored object on confirmation and record the completed upload. Clean up abandoned uploads and orphaned objects through the [queue/scheduler](0002-run-three-application-containers.md#background-processing).

The upload link names the exact size and media type. Confirmation checks both again and copies the bytes to a key that no link knows, so a link that still works cannot change a confirmed file. No transaction holds a lock while the API talks to the storage. The file and what it belongs to are separate records, so later owners can use the same rules.

A reservation counts towards the quota of its workspace until it expires or fails the check. A complete file counts until its bytes are gone, even after its owner is. Adding a file needs a view of the work item and [`attachment.create`](0006-configurable-roles-and-workflow-transitions.md). Seeing one needs only the view. Pages follow the same rules: adding a file needs the right to edit the page or, because a discussion can show files, to comment on it. It needs `attachment.create` as well unless the page has a private or restricted audience in place of roles. Nobody can delete a complete file of a page, so people who may only comment can together fill at most half of its places. Whoever may edit it can use the rest. Who may edit counts as it is when somebody adds a file. A page template shares the files of the page behind it, and a page from the template those of the template.

The cleanup reclaims expired uploads, complete files that nothing has any more and objects that no record names. It locks the record of a file but not its workspace, looks again, removes the bytes and only then the record. A failure therefore leaves something to retry and never frees room that is still taken. An upload link can outlive a cancelled reservation, so the record of an expired one stays until the last link has ended. A file with several owners stays until the last one is purged. An object without a record can be the copy of a confirmation that is still running, so only its age tells that it is lost. That age is always beyond the deadline of a request.

Check access on each request for a signed download URL. Revocation immediately prevents issuing new links. Previously issued download URLs expire within 60 seconds of issue. A transfer already under way may finish. Apply the same limit to [generated exports](0014-evaluate-reports-with-viewer-permissions.md#exports), independently of how long the file is retained.

## Archives and Trash

Archiving sets work aside for reference. Deleting a recoverable record moves it to [Trash](../../GLOSSARY.md#views-and-collaboration) for a configurable retention period, initially 30 days. Support restoration of an individual record or a deleted hierarchy.

A work item takes its sub-items along to the archive and to Trash. What went there earlier keeps its own boundary, so restoring the parent never revives it. Whoever archives, deletes, restores or purges needs the right and a view of every work item that comes along. Otherwise the whole request is refused, without telling which one stands in the way. An archived work item is read only.

Permanent deletion of a work item removes its values, links and history. Its keys stay reserved, and the histories of other work items keep their entries, which then show a hidden work item.

Require explicit permission for manual permanent deletion. Schedule cleanup after retention expires. Preserve historical activity, unrelated records and the files needed to restore retained content. For example, deleting a project folder must leave attachments recoverable while its work items remain in Trash.
