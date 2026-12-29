# Collaborative editing prototype

Real Tiptap editors change one document through Go servers, with PostgreSQL for the edits and Redis
between the servers. It answers [ticket #81](https://github.com/yhagus/grindstone/issues/81). The
results are in [the experiment's report](../../docs/research/collaboration-experiment.md).

It is a Go module of its own. The application does not import it, and its data is disposable. The
fixture routes let anyone change accounts and access, so keep it on localhost.

## Run it

```sh
make -C prototypes/collaboration run
```

This starts PostgreSQL and Redis in Docker and the server on `http://127.0.0.1:8090`, with the document
`demo`. The tokens `ada` and `bo` may edit it and `rae` may read it, for a day. Stop the server with
Ctrl+C, and remove the containers with `make -C prototypes/collaboration down`.

For a second server beside it, run `ADDR=127.0.0.1:8091 make -C prototypes/collaboration run`.

| Setting | Default | Meaning |
| --- | --- | --- |
| `ADDR` | `127.0.0.1:8090` | Address of the server |
| `ALLOWED_ORIGIN` | `http://localhost:3000` | The page that may call the server from a browser |
| `CHECK_INTERVAL` | `5s` | How often open documents look for missed edits and ended access |
| `COMPACT_AFTER` | `500` | Stored updates of a document that start a compaction |
| `DATABASE_URL`, `REDIS_ADDR` | set by `make run` | The services |

### Open the editor

In a second terminal, with the Node.js and pnpm versions of `editor/package.json`:

```sh
cd prototypes/collaboration/editor
pnpm install --frozen-lockfile
pnpm dev
```

Open `http://localhost:3000` in two windows, not `127.0.0.1`, which the server refuses. Choose `ada` in
one and `bo` or `rae` in the other. For a second server, enter `ws://127.0.0.1:8091`. To end a session:
`curl -X DELETE http://127.0.0.1:8090/fixtures/sessions/bo`. Unsaved edits live only in the window, so
reloading loses them.

## Test it

```sh
make -C prototypes/collaboration test     # the scenarios, with real editors in Node
make -C prototypes/collaboration compare  # two Go implementations of Yjs on the same documents
```

`compare` includes `TestRandomDocuments`, which has to pass before every upgrade of the library. It makes
1,000 random pages in Yjs. For others, or more:

```sh
cd prototypes/collaboration/compare
RANDOM_SEED=5001 RANDOM_DOCUMENTS=2000 go test -count=1 -v -run '^TestRandomDocuments$' .
```

They need Docker, Go, a C compiler, Node.js 22 or later and pnpm. One scenario:

```sh
cd prototypes/collaboration
go test -count=1 -timeout 20m -run '^TestCollaboration$/^two_replicas$' ./tests
```

## Protocol

`client/session.mjs` implements the client side with nothing but browser features, so a page can import
it. It needs a `Y.Doc` and an `Awareness`, and it exposes `connection`, `scope`, `unsaved`, `refused`,
`renewing` and `close` with an `onChange` callback. `client/editor.mjs` shows the Tiptap extensions:
`Collaboration` with the document and `CollaborationCaret` with `{ provider: { awareness } }`.

Connect to `ws://127.0.0.1:8090/documents/{id}/live`. Every message is one binary frame: a type as a
variable-length integer, then the content. The types and their encoding are those of y-websocket, with
the authentication and acknowledgement messages of Hocuspocus and without its document name prefix.

| Type | Message | Direction | Content |
| --- | --- | --- | --- |
| 0 | Sync | both | y-protocols sync step 1 (0), step 2 (1) or update (2), with Yjs updates in format V1 |
| 1 | Awareness | both | y-protocols awareness update |
| 2 | Authentication | to the server | 0 and the token |
| 2 | Authentication | to the client | 2 and `read-write` or `readonly` |
| 8 | Status | to the client | 1 when an edit is stored, 0 when it is refused |

1. The client sends its token as the first message, within 10 seconds.
2. The server answers with the scope. To an editor it also sends sync step 1.
3. The client sends its own step 1 and its awareness state, and gets step 2 with what it lacks.
4. An editor answers the server's step 1 with step 2, which carries every edit the server lacks.
   Only then does it send updates.
5. The server answers every step 2 and update of the client with one status, in the order it received
   them. Status 1 means that PostgreSQL has committed the edit.

**Saved or not.** An edit is unsaved until its status 1 arrives. When a connection ends, treat edits
without a status as unsaved. The next step 2 carries them again, and a repeated edit changes nothing.
After a status 0 the server refuses all updates until it has asked for step 2 again.

**Changed access.** The server sends the scope again when it changes. On `readonly`, make the editor
read-only. The token can be replaced on an open connection by sending the new one, which the server
answers with the scope. Keep the old token valid until then.

**Participants.** The server replaces `user` in every awareness state with the `id`, `name` and `color`
of the session. The local editor still sees its own state as it set it.

| Close code | Meaning | Reconnect |
| --- | --- | --- |
| 1001, 1006, 1011, 1013, 4409 | The server stops, the network failed, an internal error, too slow, updates are missing | yes, with growing delays |
| 1007 | A malformed message, or an edit no editor could show | no |
| 1009 | A message larger than 4 MiB | no |
| 4401 | The session ended, expired or belongs to another user now | after signing in |
| 4403 | The user may not read the document | no |

## Routes

Send the token as `Authorization: Bearer <token>`.

| Route | Who | Result |
| --- | --- | --- |
| `GET /documents/{id}/content` | reader | The document in Tiptap's JSON, without null attributes |
| `GET /documents/{id}/text` | reader | `text`, one line for each block |
| `POST /documents/{id}/revisions` with `name` | editor | Retains the current content |
| `GET /documents/{id}/revisions/{revision}` | reader | A retained revision with its content |
| `POST /documents/{id}/revisions/{revision}/restore` | editor | Makes it current again, for connected editors too |
| `POST /documents/{id}/copies` | reader | A new, independent document. The caller may edit it |
| `POST /documents/{id}/compact` | editor | Compacts now and reports `removedUpdates` |

The fixtures need no token. They stand in for the application's accounts and permissions, and open
connections follow a change at once.

| Route | Body |
| --- | --- |
| `PUT /fixtures/documents/{id}` | none |
| `PUT /fixtures/sessions/{token}` | `userId`, `userName`, `lifetimeMs` |
| `DELETE /fixtures/sessions/{token}` | none |
| `PUT /fixtures/documents/{id}/access/{user}` | `role`: `reader` or `editor` |
| `DELETE /fixtures/documents/{id}/access/{user}` | none |

## Code

- `cmd/collaboration`: the settings and the start.
- `internal/document`: reads, checks and writes documents. The only package that uses the Yjs library
  for content.
- `internal/store`: PostgreSQL. It checks access in the transaction that stores an edit.
- `internal/live`: connections, open documents, participants and the signals between servers.
- `internal/api`: the routes.
- `client/`: the session, a headless editor and the driver the tests use.
- `editor/`: the Nuxt page, a package of its own.
- `compare/`: the comparison, a module of its own.
