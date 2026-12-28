-- +goose Up
-- What members remind themselves of. A row belongs to one member of one workspace, and nobody
-- else reads it. Once delivered_at is set, a notification of its owner shows it.
CREATE TABLE reminders (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    -- Plain text of the owner, which stays when the source goes.
    note text NOT NULL,
    -- What the owner chose, and the moment that it meant then. A later change of the time zone
    -- database or of the preferences moves nothing.
    local_time timestamp NOT NULL,
    time_zone text NOT NULL,
    due_at timestamptz NOT NULL,
    -- NULL for a reminder that stands alone. The kind stays when the source is gone. Another
    -- kind, such as a page, needs its name here and a reference of its own like the two below.
    source text CHECK (source IN ('work_item', 'comment')),
    item_id uuid,
    comment_id uuid,
    created_at timestamptz NOT NULL,
    delivered_at timestamptz,
    UNIQUE (workspace_id, user_id, id),
    CONSTRAINT reminders_reference_check CHECK (source IS NOT NULL AND (source = 'comment' OR comment_id IS NULL) OR item_id IS NULL AND comment_id IS NULL),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (item_id),
    -- By its ID alone, because the work item of the comment can go first.
    FOREIGN KEY (comment_id) REFERENCES work_item_comments (id) ON DELETE SET NULL
);
CREATE INDEX reminders_pending_idx ON reminders (workspace_id, user_id, due_at, id) WHERE delivered_at IS NULL;
CREATE INDEX reminders_due_idx ON reminders (due_at, id) WHERE delivered_at IS NULL;
CREATE INDEX reminders_item_idx ON reminders (workspace_id, item_id) WHERE item_id IS NOT NULL;
CREATE INDEX reminders_comment_idx ON reminders (comment_id) WHERE comment_id IS NOT NULL;

-- A notification can only show a reminder of its own recipient.
ALTER TABLE notifications ADD CONSTRAINT notifications_reminder_fkey
    FOREIGN KEY (workspace_id, user_id, reminder_id) REFERENCES reminders (workspace_id, user_id, id) ON DELETE CASCADE;
CREATE INDEX notifications_reminder_idx ON notifications (reminder_id) WHERE reminder_id IS NOT NULL;

-- +goose Down
DELETE FROM notifications WHERE reminder_id IS NOT NULL;
DROP INDEX notifications_reminder_idx;
ALTER TABLE notifications DROP CONSTRAINT notifications_reminder_fkey;
DROP TABLE reminders;
