-- The server creates these tables when it starts. That suits a prototype on
-- disposable data; the application changes its schema with explicit commands.

CREATE TABLE IF NOT EXISTS documents (
    id text PRIMARY KEY,
    last_seq bigint NOT NULL DEFAULT 0,
    -- Everything up to snapshot_seq as one update.
    snapshot bytea,
    snapshot_seq bigint NOT NULL DEFAULT 0
);

-- The edits after the snapshot, numbered without gaps for each document.
CREATE TABLE IF NOT EXISTS updates (
    document_id text NOT NULL REFERENCES documents,
    seq bigint NOT NULL,
    body bytea NOT NULL,
    user_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (document_id, seq)
);

-- What a person can inspect and restore. It holds the editor's own JSON and
-- refers to no synchronization data, so compaction cannot reach it.
CREATE TABLE IF NOT EXISTS revisions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id text NOT NULL REFERENCES documents,
    name text NOT NULL,
    content json NOT NULL,
    user_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Fixtures in place of the application's accounts, sessions and permissions.
CREATE TABLE IF NOT EXISTS sessions (
    token text PRIMARY KEY,
    user_id text NOT NULL,
    user_name text NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE TABLE IF NOT EXISTS access (
    document_id text NOT NULL REFERENCES documents,
    user_id text NOT NULL,
    role text NOT NULL CHECK (role IN ('reader', 'editor')),
    PRIMARY KEY (document_id, user_id)
);
