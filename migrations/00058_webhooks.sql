-- +goose Up
CREATE TABLE webhooks (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id uuid NOT NULL,
    origin text NOT NULL,
    destination bytea NOT NULL,
    signing_key bytea NOT NULL,
    groups text NOT NULL,
    project_id uuid,
    status_id uuid,
    enabled boolean NOT NULL DEFAULT true,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships(workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX webhooks_workspace_idx ON webhooks(workspace_id, id DESC);

-- Keep access facts separate from the small set of fields that may leave a workspace.
CREATE TABLE webhook_events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    webhook_id uuid NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
    workspace_id uuid NOT NULL,
    event_group text NOT NULL,
    resource_id uuid NOT NULL,
    project_id uuid,
    status_id uuid,
    item_id uuid,
    page_id uuid,
    person_id uuid,
    activity_id uuid,
    action text NOT NULL,
    state text NOT NULL DEFAULT 'pending',
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX webhook_events_receiver_idx ON webhook_events(webhook_id,id DESC);
CREATE INDEX webhook_events_pending_idx ON webhook_events(id) WHERE state='pending';

-- +goose Down
DROP TABLE webhook_events;
DROP TABLE webhooks;
