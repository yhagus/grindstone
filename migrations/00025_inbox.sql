-- +goose Up
-- Who gets the updates of a work item. Whoever stopped following keeps a row, so that nothing
-- makes them follow again but themselves.
CREATE TABLE work_item_subscriptions (
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    user_id uuid NOT NULL,
    is_following boolean NOT NULL,
    PRIMARY KEY (item_id, user_id),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX work_item_subscriptions_user_idx ON work_item_subscriptions (workspace_id, user_id);

INSERT INTO work_item_subscriptions (workspace_id, item_id, user_id, is_following)
SELECT work_items.workspace_id, work_items.id, work_items.created_by, true
FROM work_items
JOIN workspace_memberships ON workspace_memberships.workspace_id = work_items.workspace_id AND workspace_memberships.user_id = work_items.created_by
UNION
SELECT workspace_id, item_id, user_id, true FROM work_item_assignees;

-- What the inbox of a member tells them: one row for each recipient and event. It holds no text
-- and no name, which the reader gets from the source under the rights of that moment.
-- created_at has the order in which the rows of one recipient were committed.
CREATE TABLE notifications (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder')),
    -- Tells the event from every other one. A repeated delivery finds its row by it.
    event_key text NOT NULL,
    -- Notifications with the same key are one entry of the inbox.
    group_key text NOT NULL,
    -- NULL for a reminder that stands alone.
    item_id uuid,
    comment_id uuid,
    -- The entry in the history, which goes with its work item.
    activity_id uuid,
    -- For the reminders that a later migration adds, with its reference to them.
    reminder_id uuid,
    -- The kind of an entry in the history, if the event is a change.
    change text,
    -- What the event is about, as work_item_activities.fields. It shows to whoever may view one
    -- of them, and for an empty list to whoever may view the work item.
    fields text[] NOT NULL DEFAULT '{}',
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    read_at timestamptz,
    snoozed_until timestamptz,
    archived_at timestamptz,
    UNIQUE (user_id, event_key),
    CONSTRAINT notifications_source_check CHECK (item_id IS NOT NULL OR reminder_id IS NOT NULL AND comment_id IS NULL AND activity_id IS NULL),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id, comment_id) REFERENCES work_item_comments (workspace_id, item_id, id) ON DELETE CASCADE
);
CREATE INDEX notifications_recipient_idx ON notifications (workspace_id, user_id, group_key, created_at DESC);
CREATE INDEX notifications_unread_idx ON notifications (workspace_id, user_id) WHERE read_at IS NULL;
CREATE INDEX notifications_item_idx ON notifications (workspace_id, item_id);
CREATE INDEX notifications_comment_idx ON notifications (comment_id) WHERE comment_id IS NOT NULL;
CREATE INDEX notifications_actor_idx ON notifications (actor_id);

-- +goose Down
DROP TABLE notifications;
DROP TABLE work_item_subscriptions;
