-- +goose Up
-- Who has to follow a comment up: one person at a time, whatever becomes of the thread. An
-- assignment ends with its comment and with the membership of the assignee.
CREATE TABLE comment_assignments (
    comment_id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    assignee_id uuid NOT NULL,
    assigned_by uuid REFERENCES users(id) ON DELETE SET NULL,
    assigned_at timestamptz NOT NULL,
    completed_at timestamptz,
    FOREIGN KEY (workspace_id, item_id, comment_id) REFERENCES work_item_comments (workspace_id, item_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, assignee_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX comment_assignments_assignee_idx ON comment_assignments (workspace_id, assignee_id);
CREATE INDEX comment_assignments_assigner_idx ON comment_assignments (assigned_by);

-- The work items that were created from comments. The client makes a key for each conversion, so
-- a repeated request finds the work item of the first one.
CREATE TABLE comment_conversions (
    comment_id uuid NOT NULL,
    conversion_key uuid NOT NULL,
    workspace_id uuid NOT NULL,
    -- That of the comment.
    item_id uuid NOT NULL,
    -- NULL once the work item is purged. The key stays used.
    converted_item_id uuid,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (comment_id, conversion_key),
    FOREIGN KEY (workspace_id, item_id, comment_id) REFERENCES work_item_comments (workspace_id, item_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, converted_item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (converted_item_id)
);
CREATE UNIQUE INDEX comment_conversions_item_idx ON comment_conversions (workspace_id, converted_item_id);

-- +goose Down
-- The former code knows neither the entries nor a notification about them.
DELETE FROM notifications WHERE kind = 'assigned_comment';
DELETE FROM work_item_activities WHERE kind IN ('comment_assigned', 'comment_unassigned', 'comment_assignment_completed', 'comment_assignment_reopened', 'comment_converted');
DROP TABLE comment_conversions;
DROP TABLE comment_assignments;
