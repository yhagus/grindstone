# Collaborative editing through Go

[Result](#result) · [Reproduce](#reproduce) · [Scenarios](#observed-results) · [Wire format](#wire-format) · [Persistence](#persistence) · [Library](#go-library-for-yjs) · [Limits](#limits-and-open-risks) · [Integrated design](#recommendation-for-the-integrated-design)

Experiment for [ticket #81](https://github.com/yhagus/grindstone/issues/81), stories 6 to 10, 18 and 19 of
[Spec 13](../reviews/spec-13.md), run on 29 December 2026. The code is in
[`prototypes/collaboration`](../../prototypes/collaboration/README.md).

## Result

**Go alone is enough.** Tiptap 3.35.3 and Yjs 13.6.33 edit together through a Go server with PostgreSQL and
Redis. The server also reads text, restores old content and creates documents without a JavaScript
runtime, so the [three application containers](../adr/0002-run-three-application-containers.md) stay as they are.
Nothing found blocks the integrated design.

| Question | Choice |
| --- | --- |
| Wire format | y-websocket messages with Yjs updates V1, plus the status message of Hocuspocus as acknowledgement |
| Go library | `github.com/Deln0r/ygo` v1.74.0, behind one package |
| Persistence | Numbered updates and one snapshot for each document in PostgreSQL. Revisions apart, as Tiptap JSON |
| Between servers | Redis Pub/Sub says that a document changed. The edit itself comes from PostgreSQL |

**What was not tested:** no browser has opened an editor. The editors ran in Node with jsdom, which has no
layout. Keyboard input, input methods, selection by mouse and the drawing of cursors remain open.

The Nuxt page in `prototypes/collaboration/editor/` type checks and builds with `client/session.mjs`
unchanged. It must load a single copy of Yjs, which `dedupe` in its configuration ensures. No browser
has opened it, so typing, cursors, participants and the status display are unverified.

## Reproduce

```sh
make -C prototypes/collaboration test     # all scenarios, about a minute
make -C prototypes/collaboration compare  # the two libraries, about half a minute
make -C prototypes/collaboration run      # the server, for trying it
```

The tests build the server with the race detector, start PostgreSQL 18.7 and Redis 8.2.13 from
`deploy/compose/dependencies.yaml` and run every participant as a Node process of its own. They ran with
Go 1.27.5 and Node.js 22.24.0 on 4 CPUs.

## Observed results

All 15 scenarios of `TestCollaboration` passed, and the race detector reported nothing.

| Scenario | What was seen |
| --- | --- |
| `concurrent_edits` | Two editors type at both ends of a paragraph and both show `Ada was here, shared, said Bo`. Ada sees Bo's name and cursor. Bo claimed another name, and the server replaced it |
| `interrupted_network` | A proxy cuts one editor off while both type. The offline edit counts as unsaved. After the return both show `offline base online` |
| `lost_acknowledgement` | The edit is stored and the answer is lost. The editor shows it as unsaved, sends it again and the text stays `one two` |
| `duplicate_update` | A second connection repeats edits four times. Each is acknowledged and none is stored again |
| `read_only` | A reader's edits get status 0 and are not stored. Reading goes on. Saving, restoring and compacting answer 403 |
| `changed_role` | An open editor becomes a reader at once. An edit made meanwhile stays local and is stored when the role returns. Without access the connection closes with 4403 and later edits do not arrive |
| `unannounced_change` | The role changes in the database and no server is told. The next edit is still refused |
| `ended_session` | Revocation, expiry and another user behind the token close the connection with 4401. A renewed token keeps it open |
| `restart` | `SIGKILL` with nobody connected loses no acknowledged edit. After an orderly stop an editor reconnects and its offline edit is stored |
| `two_replicas` | Editors on two servers converge and see each other. With Redis cut off, edits are still stored and reach the other server at its next check. Access removed on one server closes the connection on the other |
| `text_and_compaction` | Text and content equal the known literals before compaction, after it and after a `SIGKILL`. A revision saved before stays readable. An editor who was offline meanwhile converges |
| `automatic_compaction` | 1,000 single letters were typed and acknowledged in 1.9 to 2.5 seconds, compacted every 100 updates, with no letter lost |
| `restore` | Restoring A over B shows A in both open editors and leaves B readable. Editing goes on, and B can be restored after it |
| `copy` | A copy has the same content. Edits of the copy and the original do not reach each other |
| `malformed` | Ten kinds of bad messages close only the connection that sent them. A missing or unknown token and a foreign page are refused |

Failures found on the way, all handled in the prototype:

- **A valid update can break every editor.** Text placed directly in the root is correct Yjs, but Tiptap's
  binding throws `Method unimplemented` for everybody who opens the document. The server has to check
  the content of an edit, not only its bytes. It refuses text outside a block, objects embedded in a text
  and more than 100 nested levels.
- **Participants stayed invisible after a reconnect** for up to 15 seconds, because the awareness protocol
  ignores a state whose clock it knows. The client now raises its clock and forgets the others' clocks.
- **A missing deletion cannot be noticed.** Deletions carry no clock in Yjs, so neither library reports the
  gap. The order of one connection and the full handshake after every refusal cover this. A design
  that sends updates over an unordered channel would not be safe.
- **Two people who replace the whole content get it twice**, since Yjs keeps both insertions. An editor
  must never call `setContent` on a shared document to load it.

## Wire format

The [README of the prototype](../../prototypes/collaboration/README.md#protocol) describes every message and
close code. The reasons:

- **V1 updates.** y-protocols and the providers send V1. V2 is smaller, but the chosen library can check
  a whole V1 update strictly and has no such check for V2.
- **An answer for each edit.** y-websocket has no acknowledgement. The status message of Hocuspocus says
  stored or refused for each edit in order. It is sent after the commit, so the page can tell unsaved from
  saved edits. No message type had to be invented.
- **The token travels in the first message**, never in the URL, because URLs end up in logs. A new token can
  be sent on the open connection.
- **A handshake after every doubt.** After a refusal, a gap or a lost connection the server asks for
  everything it lacks. The client needs no queue of its own, since the document is the queue.

## Persistence

Each edit is one transaction. It locks the session and the role, checks them, numbers the edit and
stores it. The server then answers the author, passes the edit on and signals the other servers.

- **Access is checked where the edit is stored.** A revocation that has committed therefore stops every
  later edit, even when Redis is down. Reading ends with the signal, or at the next check without it.
- **The copy in memory holds only committed edits**, so it can be dropped at any time. After a refused
  edit the server loads it again.
- **Redis carries no edit.** A signal only says that there is something to read. If one is lost, the
  check every five seconds finds the difference by number. The cost is one indexed query on each
  other server that has the document open.
- **Compaction** joins the snapshot and the updates into a new snapshot under the lock of the document.
  It drops deleted text for good.
- **Revisions are Tiptap JSON in a table of their own.** They survive compaction and a change of library,
  and exports can read them directly. Yjs snapshots were rejected: they need all deleted
  content to be kept, which compaction would then have to preserve.
- **Restoring** deletes the current blocks and inserts the old ones as an ordinary edit, after saving the
  current content as a revision.

Measured on a document of 500 paragraphs after 5,000 edits, with 22 KB of text and 83 KB of state: loading
takes 4 to 6 ms, extracting the text 0.3 ms and checking the content 0.14 ms for each edit.

## Go library for Yjs

Both candidates are written in pure Go and are called ygo. Both got the same updates, made by Tiptap: a document
with every shape a page needs, a concurrent edit replayed twice and in reverse, and 5,000 single edits.
Tiptap then read what Go wrote.

| | [Deln0r/ygo](https://github.com/Deln0r/ygo) v1.74.0 | [reearth/ygo](https://github.com/reearth/ygo) v1.67.0 |
| --- | --- | --- |
| License | MIT | MIT |
| Maintenance | v1.0 in June 2026, latest 16 December 2026. One named maintainer | v1.0 in April 2026, latest 28 December 2026. Published by the organization Re:Earth |
| Modules the core needs | none | none, but its `go.mod` names more |
| Effect on our `go.mod` | none | raises gorilla/websocket to a pre-release of 1.5.4 and go-redis to 9.18.0 |
| Apply, state vector, difference, merge | correct | correct |
| Read nodes, marks and attributes | correct | correct |
| Write content that Tiptap reads unchanged | correct | correct through `ApplyDelta`. `Insert` gives text without marks the format before it, which it documents |
| 20,000 damaged updates | no panic, no hang, under 64 MB each | the same |
| Bytes after an update | refused by `ValidateUpdate` | ignored |
| Load the long document | 4 to 6 ms | 2 to 3 ms |
| 110 KB update built to be slow | 32 to 48 ms | 2.7 to 3.1 s, and it has an option that bounds the work |

**Recommendation: Deln0r/ygo.** It leaves the application's dependencies alone, checks input strictly and
stayed fast on the hostile update. Its risk is a single maintainer and a young project with frequent
releases, which is also true in part of the alternative. Keep it behind one package, pin the version and
run the comparison before each upgrade. The same tests pass with reearth/ygo, so it is a
working replacement. I could not read issues or contributor counts on GitHub from this environment;
the dates come from the Go module proxy.

## Limits and open risks

- **An editor can harm the document in ways Yjs allows.** Yjs does not verify who a client ID belongs to.
  An authorized editor can use up the clock of another's client ID, after which the edits of that person are
  taken for repeats and dropped. #83 should refuse an update that adds content under a client ID
  that another open connection uses.
- **The server does not know the editor's schema.** Yjs data that breaks it is stored, and an open editor
  then repairs it by deleting nodes. The server's lists of inline nodes and repeatable marks have to follow
  the editor's extensions.
- **Restoring replaces every block.** Cursors jump, and text typed at the same moment into an old
  paragraph is lost from the current document. Discussions anchored by position lose their
  place, while those anchored by a mark return with the old text. Replacing only the blocks that differ would
  soften this.
- **Work offline across a restore or a compaction** merges, but an edit inside a paragraph deleted meanwhile
  disappears, as in any use of Yjs.
- **No limit on the rate or the total size** of a document, only 4 MiB for a message. Each keystroke is a
  transaction. Joining the edits of about 50 ms in the client would cut that and delay the
  saved state by as much.
- **Checks query each connection separately**, and one Redis channel serves all documents. Both suit a
  small installation.
- **A revoked reader may still receive an update** in the moment between the change and its signal, or until
  the next check when the signal is lost. I did not measure that moment.
- Large documents, hundreds of participants, long sessions and slow networks were not measured.

## Recommendation for the integrated design

1. Take the protocol as it is, on a route of the Go API, and reuse `client/session.mjs` in the web
   application. Replace the fixtures with the session and permission checks of the application, in the
   transaction that stores the edit.
2. Add tables for updates, snapshots and Page Versions through a migration. Let the worker compact, and
   keep Page Versions as Tiptap JSON with their own retention.
3. Keep `internal/document` as the only user of the library, and extend its lists with every new
   extension of the editor. Test each extension by writing it from Go and reading it in Tiptap.
4. Update the search text in the background from the stored document, not on each edit.
5. Add limits for the size of a document and the rate of edits, and the check of client IDs.
6. Exclude `prototypes/` in `.dockerignore`, or delete the prototype once the integrated editor passes the
   same scenarios.
