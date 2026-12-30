-- +goose Up
CREATE TABLE saved_reports (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    name text NOT NULL,
    presentation text NOT NULL CHECK (presentation IN ('table', 'bar', 'line', 'pie', 'number')),
    definition jsonb NOT NULL,
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, owner_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX saved_reports_owner ON saved_reports (workspace_id, owner_id, id);

-- +goose Down
DROP TABLE saved_reports;
