# Synchronize pages through the Go API

Use [Tiptap collaboration](https://tiptap.dev/docs/editor/extensions/functionality/collaboration) and [Yjs document updates](https://docs.yjs.dev/api/document-updates) in Nuxt. The Go API owns WebSocket connections, authorization and persistence. This keeps simultaneous editing within the [three application containers](0002-run-three-application-containers.md#deployment-boundary).

## Responsibilities

- The browser edits the shared document, exchanges incremental updates and shows connected participants. After a disconnect it reconciles missing changes.
- The API checks permission to open the page and permission to edit it separately. Reevaluate access when a role, membership, page restriction or active identity changes. Enforce changes on existing connections.
- PostgreSQL stores document updates and snapshots. Redis distributes live changes across replicas and carries temporary presence. Recovery of saved content must work after a restart with no connected editors.
- A synchronization snapshot enables reconstruction. A [page version](0010-organize-and-share-collaborative-pages.md#editing-and-recovery) is a revision a person can inspect and restore. Compacting synchronization data must preserve retained versions.

## Prototype before committing to the wire format

Validate the browser and Go implementation in an isolated prototype before building the full page editor. Demonstrate two editors making concurrent edits, reconnection after missed messages, duplicate delivery, a read-only participant, revocation during an open session and recovery of acknowledged edits after an API restart.

Also demonstrate how the backend obtains the current page text for search, exports and version restoration. A successful relay of binary updates alone leaves those requirements unverified. Record the tested compatibility and persistence choices, and bring any required change to the deployment architecture back for a decision.
