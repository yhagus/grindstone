# Synchronize pages through the Go API

Use [Tiptap collaboration](https://tiptap.dev/docs/editor/extensions/functionality/collaboration) and [Yjs document updates](https://docs.yjs.dev/api/document-updates) in Nuxt. The Go API owns WebSocket connections, authorization and persistence. This keeps simultaneous editing within the [three application containers](0002-run-three-application-containers.md#deployment-boundary).

## Responsibilities

- The browser edits the shared document, exchanges incremental updates and shows connected participants. After a disconnect it reconciles missing changes.
- The API checks permission to open the page and permission to edit it separately. Reevaluate access when a role, membership, page restriction or active identity changes. Enforce changes on existing connections.
- PostgreSQL stores document updates and snapshots. Redis distributes live changes across replicas and carries temporary presence. Recovery of saved content must work after a restart with no connected editors.
- A synchronization snapshot enables reconstruction. A [page version](0010-organize-and-share-collaborative-pages.md#editing-and-recovery) is a revision a person can inspect and restore. Compacting synchronization data must preserve retained versions.

## Decision after the prototype

The [experiment](../research/collaboration-experiment.md) showed that Go alone is enough, so the deployment stays as it is. The API integrates its design:

- **Wire format.** y-websocket messages with Yjs updates V1, and the token and status messages of Hocuspocus. A status follows the commit of an edit and names the
  reason of a refusal. [The README](../../README.md#writing-on-pages) describes the protocol.
- **Library.** `github.com/Deln0r/ygo`, pinned and used by `internal/document` alone. `internal/biz` sees the port `PageDocument`. The server does not
  tidy formats as Yjs does, because it could [remove a mark that an editor keeps](../research/collaboration-experiment.md#random-documents).
- **Persistence.** Numbered updates and one snapshot for each page. The transaction that stores an edit locks the document, first applies what other replicas
  stored, and checks the session, the rights, the content, the size and the authors. A duplicate stores nothing.
- **Between replicas.** Redis announces the new revision and carries participants. The edit itself comes from PostgreSQL.
- **Schema.** One list in `internal/biz` names the nodes, marks and attributes of a page. The server refuses anything else, because an open editor would throw or
  delete it for everybody. The list forbids only what a single edit can cause, since merged edits can be unusual without anybody's fault.
- **Client IDs.** An ID belongs to the first author who wrote under it on a page. Without that somebody could use up the clock of another author, whose edits
  Yjs would then drop without a word. The price is one row for each document that somebody opened and wrote in.
- **Search text.** A worker extracts it from the stored document, a few seconds late. Extracting it with each edit would write the whole text for one letter.
  Reading and exporting a page use the document itself.
- **Limits.** The size of a page and of a message, the messages of a connection and the pages that a user has open are bounded. The document of the client keeps what
  was refused, so nothing is lost without notice.

Compacting drops deleted text. Page versions therefore need tables of their own that do not refer to updates.

## Edits in blocks that the application replaced

Yjs has no way to replace a block and keep what others write in the former one at the same time: it deletes their text as it arrives. Between people that is
the usual result of a deletion. After a restoration it would lose text that was acknowledged as stored, which somebody wrote offline.

- **What is kept.** Each change of the application that removes blocks stores the document from just before it, and the change itself. Neither refers to
  updates, so compacting, a restart and another replica make no difference.
- **What counts as lost.** An edit is applied to that document with and without the change. What shows only without it was taken away by the change, and
  not by a person. This also finds the right one of several restorations in a row.
- **Where it goes.** The document without the change becomes a [page version](0010-organize-and-share-collaborative-pages.md#editing-and-recovery), in the transaction
  that stores the edit. An acknowledged edit is therefore on the page or in a version. An edit that cannot be recovered within the limits is refused.
- **Cost.** Each restoration stores the document once more until the retention of versions is over. Edits that lose nothing cost no query.
- **Limits.** The client has to send what it wrote before it takes in the restoration, because its own document forgets the text then. After a refused edit
  it sends its whole document, without that text. An edit that arrives after the retention is over is stored without effect.

Rebuilding a page by changing the text inside its blocks would lose less, but still what is written in a block that has no counterpart.

## Prototype before committing to the wire format

Validate the browser and Go implementation in an isolated prototype before building the full page editor. Demonstrate two editors making concurrent edits, reconnection after missed messages, duplicate delivery, a read-only participant, revocation during an open session and recovery of acknowledged edits after an API restart.

Also demonstrate how the backend obtains the current page text for search, exports and version restoration. A successful relay of binary updates alone leaves those requirements unverified. Record the tested compatibility and persistence choices, and bring any required change to the deployment architecture back for a decision.
