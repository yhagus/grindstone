-- +goose Up
-- How the review of intake requests names its stages. A workspace has each kind once, and what a kind
-- means never changes. Its members choose the name, the color and the order.
CREATE TABLE triage_statuses (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('submitted', 'under_review', 'needs_information', 'snoozed', 'duplicate', 'rejected', 'accepted')),
    name text NOT NULL,
    color text NOT NULL,
    position integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT triage_statuses_kind_key UNIQUE (workspace_id, kind),
    CONSTRAINT triage_statuses_name_key UNIQUE (workspace_id, name)
);
-- A new workspace receives the same from biz.seedTriageStatuses.
INSERT INTO triage_statuses (id, workspace_id, kind, name, color, position)
SELECT gen_random_uuid(), workspaces.id, seeded.kind, seeded.name, seeded.color, seeded.position
FROM workspaces CROSS JOIN (VALUES
    ('submitted', 'Submitted', '#0091ff', 0),
    ('under_review', 'Under Review', '#3451b2', 1),
    ('needs_information', 'Needs Information', '#ffc53d', 2),
    ('snoozed', 'Snoozed', '#646464', 3),
    ('duplicate', 'Duplicate', '#8e4ec6', 4),
    ('rejected', 'Rejected', '#c62a2f', 5),
    ('accepted', 'Accepted', '#299764', 6)) AS seeded (kind, name, color, position);

-- Where the review of a request is. updated_at is later after each change of that. snoozed_until is set
-- while the request is snoozed. A duplicate names a request or a work item, until that is purged, and an
-- accepted request names the work item that it became, until that is purged.
ALTER TABLE intake_requests
    ADD COLUMN status text NOT NULL DEFAULT 'submitted',
    ADD COLUMN updated_at timestamptz,
    ADD COLUMN snoozed_until timestamptz,
    ADD COLUMN duplicate_request_id uuid,
    ADD COLUMN duplicate_item_id uuid,
    ADD COLUMN work_item_id uuid;
UPDATE intake_requests SET updated_at = COALESCE(submitted_at, created_at);
ALTER TABLE intake_requests
    ALTER COLUMN updated_at SET NOT NULL,
    ADD FOREIGN KEY (workspace_id, status) REFERENCES triage_statuses (workspace_id, kind),
    ADD FOREIGN KEY (workspace_id, duplicate_request_id) REFERENCES intake_requests (workspace_id, id) ON DELETE SET NULL (duplicate_request_id),
    ADD FOREIGN KEY (workspace_id, duplicate_item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (duplicate_item_id),
    ADD FOREIGN KEY (workspace_id, work_item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (work_item_id),
    ADD CONSTRAINT intake_requests_review_check CHECK (submitted_at IS NOT NULL OR status = 'submitted'),
    ADD CONSTRAINT intake_requests_snooze_check CHECK ((status = 'snoozed') = (snoozed_until IS NOT NULL)),
    ADD CONSTRAINT intake_requests_duplicate_check CHECK (num_nonnulls(duplicate_request_id, duplicate_item_id) <= CASE status WHEN 'duplicate' THEN 1 ELSE 0 END AND duplicate_request_id <> id),
    ADD CONSTRAINT intake_requests_acceptance_check CHECK (work_item_id IS NULL OR status = 'accepted');
CREATE UNIQUE INDEX intake_requests_work_item_idx ON intake_requests (workspace_id, work_item_id) WHERE work_item_id IS NOT NULL;
CREATE INDEX intake_requests_duplicate_request_idx ON intake_requests (workspace_id, duplicate_request_id) WHERE duplicate_request_id IS NOT NULL;
CREATE INDEX intake_requests_duplicate_item_idx ON intake_requests (workspace_id, duplicate_item_id) WHERE duplicate_item_id IS NOT NULL;
CREATE INDEX intake_requests_snoozed_idx ON intake_requests (snoozed_until, id) WHERE status = 'snoozed';

-- What the reviewers and the author of a request wrote to each other. Nothing changes a message. The
-- account is NULL once it is gone.
CREATE TABLE intake_request_messages (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    request_id uuid NOT NULL,
    author_id uuid REFERENCES users(id) ON DELETE SET NULL,
    body text NOT NULL,
    -- Whether the author of the request was asked for information with it.
    is_question boolean NOT NULL,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (workspace_id, request_id) REFERENCES intake_requests (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX intake_request_messages_request_idx ON intake_request_messages (workspace_id, request_id, created_at, id);
CREATE INDEX intake_request_messages_author_idx ON intake_request_messages (author_id);

-- The changes of status of a request. actor_id is NULL for the end of a snooze, which is the kind
-- expired, and once the account is gone.
CREATE TABLE intake_request_events (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    request_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('moved', 'asked', 'answered', 'snoozed', 'resumed', 'expired', 'marked_duplicate', 'rejected', 'reopened', 'accepted')),
    status_before text NOT NULL,
    status_after text NOT NULL,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    message text NOT NULL,
    snoozed_until timestamptz,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (workspace_id, request_id) REFERENCES intake_requests (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX intake_request_events_request_idx ON intake_request_events (workspace_id, request_id, created_at, id);
CREATE INDEX intake_request_events_actor_idx ON intake_request_events (actor_id);

ALTER TABLE notifications ADD COLUMN request_id uuid,
    ADD FOREIGN KEY (workspace_id, request_id) REFERENCES intake_requests (workspace_id, id) ON DELETE CASCADE,
    DROP CONSTRAINT notifications_source_check,
    ADD CONSTRAINT notifications_source_check CHECK (CASE num_nonnulls(item_id, page_id, request_id) WHEN 0 THEN reminder_id IS NOT NULL AND comment_id IS NULL AND activity_id IS NULL
        WHEN 1 THEN (item_id IS NOT NULL OR activity_id IS NULL) AND (request_id IS NULL OR comment_id IS NULL) ELSE false END),
    DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation',
        'approval_requested', 'approval_decided', 'approval_invalidated', 'intake_message', 'intake_decided'));
CREATE INDEX notifications_request_idx ON notifications (workspace_id, request_id) WHERE request_id IS NOT NULL;

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'intake.triage'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code knows neither the permission, in whatever role it is, nor the notifications, and has
-- no handler for the events.
DELETE FROM role_permissions WHERE permission = 'intake.triage';
DELETE FROM outbox_events WHERE kind = 'intake.reviewed';
DELETE FROM notifications WHERE request_id IS NOT NULL;
ALTER TABLE notifications DROP CONSTRAINT notifications_source_check,
    DROP COLUMN request_id,
    ADD CONSTRAINT notifications_source_check CHECK (CASE num_nonnulls(item_id, page_id) WHEN 0 THEN reminder_id IS NOT NULL AND comment_id IS NULL AND activity_id IS NULL
        WHEN 1 THEN item_id IS NOT NULL OR activity_id IS NULL ELSE false END),
    DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation',
        'approval_requested', 'approval_decided', 'approval_invalidated'));
DROP TABLE intake_request_events;
DROP TABLE intake_request_messages;
-- The work items stay. An accepted request returns to the queue without a sign of its own.
ALTER TABLE intake_requests DROP CONSTRAINT intake_requests_review_check,
    DROP CONSTRAINT intake_requests_snooze_check,
    DROP CONSTRAINT intake_requests_duplicate_check,
    DROP CONSTRAINT intake_requests_acceptance_check,
    DROP COLUMN status,
    DROP COLUMN updated_at,
    DROP COLUMN snoozed_until,
    DROP COLUMN duplicate_request_id,
    DROP COLUMN duplicate_item_id,
    DROP COLUMN work_item_id;
DROP TABLE triage_statuses;
