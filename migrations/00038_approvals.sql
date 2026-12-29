-- +goose Up
-- Who asks whether a work item may take a transition. The statuses reference nothing and keep
-- their names, so that the history outlives them.
CREATE TABLE approval_requests (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    from_status_id uuid NOT NULL,
    from_status_name text NOT NULL,
    to_status_id uuid NOT NULL,
    to_status_name text NOT NULL,
    -- NULL once the account is gone.
    requester_id uuid REFERENCES users(id) ON DELETE SET NULL,
    -- That of the latest submission.
    state text NOT NULL CHECK (state IN ('pending', 'approved', 'rejected', 'withdrawn')),
    created_at timestamptz NOT NULL,
    UNIQUE (workspace_id, item_id, id),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX approval_requests_item_idx ON approval_requests (workspace_id, item_id, created_at DESC, id DESC);
CREATE UNIQUE INDEX approval_requests_pending_idx ON approval_requests (item_id, from_status_id, to_status_id) WHERE state = 'pending';
CREATE INDEX approval_requests_requester_idx ON approval_requests (requester_id);

-- Each round of a request, numbered from 1. A later one leaves it with its decisions.
CREATE TABLE approval_submissions (
    request_id uuid NOT NULL REFERENCES approval_requests(id) ON DELETE CASCADE,
    number integer NOT NULL CHECK (number > 0),
    -- The thresholds and the IDs of the reviewers and roles of that time, in the order of the steps.
    steps jsonb NOT NULL,
    submitted_by uuid REFERENCES users(id) ON DELETE SET NULL,
    submitted_at timestamptz NOT NULL,
    state text NOT NULL CHECK (state IN ('pending', 'approved', 'rejected', 'withdrawn')),
    closed_at timestamptz,
    PRIMARY KEY (request_id, number),
    CONSTRAINT approval_submissions_closed_check CHECK ((state = 'pending') = (closed_at IS NULL))
);
CREATE INDEX approval_submissions_submitter_idx ON approval_submissions (submitted_by);

CREATE TABLE approval_decisions (
    request_id uuid NOT NULL,
    submission integer NOT NULL,
    -- The position of the step from 0.
    step integer NOT NULL CHECK (step >= 0),
    -- NULL once the account is gone. The decision still counts.
    reviewer_id uuid REFERENCES users(id) ON DELETE SET NULL,
    outcome text NOT NULL CHECK (outcome IN ('approved', 'rejected')),
    reason text NOT NULL,
    decided_at timestamptz NOT NULL,
    -- One person counts once in a step.
    CONSTRAINT approval_decisions_reviewer_key UNIQUE (request_id, submission, step, reviewer_id),
    CONSTRAINT approval_decisions_reason_check CHECK ((outcome = 'rejected') = (reason <> '')),
    FOREIGN KEY (request_id, submission) REFERENCES approval_submissions (request_id, number) ON DELETE CASCADE
);
CREATE INDEX approval_decisions_reviewer_idx ON approval_decisions (reviewer_id);

ALTER TABLE notifications ADD COLUMN approval_id uuid,
    ADD COLUMN approval_submission integer,
    -- Only for a review that is requested.
    ADD COLUMN approval_step integer,
    ADD CONSTRAINT notifications_approval_check CHECK ((approval_id IS NULL) = (approval_submission IS NULL) AND (approval_step IS NULL OR approval_id IS NOT NULL)),
    ADD FOREIGN KEY (workspace_id, item_id, approval_id) REFERENCES approval_requests (workspace_id, item_id, id) ON DELETE CASCADE,
    DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation',
        'approval_requested', 'approval_decided'));
CREATE INDEX notifications_approval_idx ON notifications (approval_id) WHERE approval_id IS NOT NULL;
ALTER TABLE notification_choices DROP CONSTRAINT notification_choices_event_check,
    ADD CONSTRAINT notification_choices_event_check CHECK (event IN ('assignments', 'mentions', 'replies', 'status_changes', 'due_dates', 'approvals', 'followed_items'));

-- A preset that lost the right to create work was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'approval.request'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'work_item.create'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin', 'member')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code knows neither the permission, in whatever role it is, nor the entries, and has no
-- words for the notifications and no handler for the events.
DELETE FROM role_permissions WHERE permission = 'approval.request';
DELETE FROM work_item_activities WHERE kind IN ('approval_requested', 'approval_granted', 'approval_rejected', 'approval_withdrawn');
DELETE FROM outbox_events WHERE kind IN ('approval.opened', 'approval.decided');
DELETE FROM notification_choices WHERE event = 'approvals';
ALTER TABLE notification_choices DROP CONSTRAINT notification_choices_event_check,
    ADD CONSTRAINT notification_choices_event_check CHECK (event IN ('assignments', 'mentions', 'replies', 'status_changes', 'due_dates', 'followed_items'));
DELETE FROM notifications WHERE kind IN ('approval_requested', 'approval_decided');
ALTER TABLE notifications DROP COLUMN approval_id,
    DROP COLUMN approval_submission,
    DROP COLUMN approval_step,
    DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation'));
DROP TABLE approval_decisions;
DROP TABLE approval_submissions;
DROP TABLE approval_requests;
