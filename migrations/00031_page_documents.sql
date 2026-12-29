-- +goose Up
-- What is on a page, as a Yjs document. A page without a row is empty and has revision 0. snapshot
-- holds every update up to snapshot_revision as one, page_updates those after it, and
-- pending_bytes is what the latter take. unsettled is set by each update until a worker brought
-- page_texts up to date. The application numbers the updates without gaps while it holds the row.
--
-- A snapshot only saves storage: it drops deleted text for good. What somebody can go back to
-- belongs in tables of its own.
CREATE TABLE page_documents (
    page_id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    revision bigint NOT NULL DEFAULT 0,
    snapshot bytea,
    snapshot_revision bigint NOT NULL DEFAULT 0,
    pending_bytes bigint NOT NULL DEFAULT 0,
    unsettled boolean NOT NULL DEFAULT false,
    CHECK (snapshot_revision BETWEEN 0 AND revision),
    CHECK ((snapshot IS NULL) = (snapshot_revision = 0)),
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX page_documents_page_idx ON page_documents (workspace_id, page_id);
CREATE INDEX page_documents_unsettled_idx ON page_documents (page_id) WHERE unsettled;

CREATE TABLE page_updates (
    page_id uuid NOT NULL REFERENCES page_documents (page_id) ON DELETE CASCADE,
    revision bigint NOT NULL CHECK (revision > 0),
    body bytea NOT NULL,
    PRIMARY KEY (page_id, revision)
);

-- Whose replica of the document each Yjs client ID is, for good. Without a user it belongs to the
-- application or to a deleted account, so nobody can write under it any more.
CREATE TABLE page_clients (
    page_id uuid NOT NULL REFERENCES page_documents (page_id) ON DELETE CASCADE,
    client_id bigint NOT NULL,
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    PRIMARY KEY (page_id, client_id)
);
CREATE INDEX page_clients_user_idx ON page_clients (user_id);

-- The text of a page at a revision, for searches. It is a moment behind the document.
CREATE TABLE page_texts (
    page_id uuid PRIMARY KEY REFERENCES page_documents (page_id) ON DELETE CASCADE,
    workspace_id uuid NOT NULL,
    revision bigint NOT NULL,
    text text NOT NULL
);
CREATE INDEX page_texts_workspace_idx ON page_texts (workspace_id);

-- +goose Down
DROP TABLE page_texts;
DROP TABLE page_clients;
DROP TABLE page_updates;
DROP TABLE page_documents;
