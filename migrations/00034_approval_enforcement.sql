-- +goose Up
-- What a transition requires of a submission. All are NULL for one that the requester chose the steps
-- of, which gates nothing. A submission from before this migration is such a one.
ALTER TABLE approval_submissions
    -- A digest of the transition with its steps and material fields at that time.
    ADD COLUMN policy text,
    -- Digests of the values that the reviewers saw, by the key of the material field.
    ADD COLUMN material jsonb,
    -- When the transition was taken, which uses the approval up.
    ADD COLUMN used_at timestamptz,
    -- Why the submission is invalidated, and the keys of the material fields that changed.
    ADD COLUMN invalidation text CHECK (invalidation IN ('material_change', 'policy_change', 'transition_gone')),
    ADD COLUMN changed_fields jsonb,
    ADD CONSTRAINT approval_submissions_policy_check CHECK ((policy IS NULL) = (material IS NULL)),
    ADD CONSTRAINT approval_submissions_used_check CHECK (used_at IS NULL OR state = 'approved' AND policy IS NOT NULL),
    DROP CONSTRAINT approval_submissions_state_check,
    ADD CONSTRAINT approval_submissions_state_check CHECK (state IN ('pending', 'approved', 'rejected', 'withdrawn', 'invalidated')),
    ADD CONSTRAINT approval_submissions_reason_check CHECK ((state = 'invalidated') = (invalidation IS NOT NULL) AND (invalidation IS NULL) = (changed_fields IS NULL));
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_state_check,
    ADD CONSTRAINT approval_requests_state_check CHECK (state IN ('pending', 'approved', 'rejected', 'withdrawn', 'invalidated'));
-- For a change of a transition, which concerns every work item. The other states never change again.
CREATE INDEX approval_requests_transition_idx ON approval_requests (workspace_id, from_status_id, to_status_id) WHERE state IN ('pending', 'approved');

ALTER TABLE notifications DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation',
        'approval_requested', 'approval_decided', 'approval_invalidated'));

-- +goose Down
-- The former code would refuse every work item at an unknown requirement.
UPDATE workflow_transitions SET requirements = COALESCE((SELECT jsonb_agg(entry ORDER BY position) FROM jsonb_array_elements(requirements) WITH ORDINALITY AS kept(entry, position) WHERE entry ->> 'kind' <> 'approval'), '[]')
WHERE requirements @> '[{"kind": "approval"}]';
DELETE FROM notifications WHERE kind = 'approval_invalidated';
ALTER TABLE notifications DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation',
        'approval_requested', 'approval_decided'));
DELETE FROM work_item_activities WHERE kind = 'approval_invalidated';
DELETE FROM outbox_events WHERE kind = 'approval.invalidated';
DROP INDEX approval_requests_transition_idx;
-- Invalidated reviews keep their decisions as withdrawn ones, which can be submitted again.
ALTER TABLE approval_submissions DROP CONSTRAINT approval_submissions_reason_check,
    DROP CONSTRAINT approval_submissions_state_check,
    DROP CONSTRAINT approval_submissions_used_check,
    DROP CONSTRAINT approval_submissions_policy_check;
UPDATE approval_submissions SET state = 'withdrawn' WHERE state = 'invalidated';
ALTER TABLE approval_submissions ADD CONSTRAINT approval_submissions_state_check CHECK (state IN ('pending', 'approved', 'rejected', 'withdrawn')),
    DROP COLUMN policy,
    DROP COLUMN material,
    DROP COLUMN used_at,
    DROP COLUMN invalidation,
    DROP COLUMN changed_fields;
ALTER TABLE approval_requests DROP CONSTRAINT approval_requests_state_check;
UPDATE approval_requests SET state = 'withdrawn' WHERE state = 'invalidated';
ALTER TABLE approval_requests ADD CONSTRAINT approval_requests_state_check CHECK (state IN ('pending', 'approved', 'rejected', 'withdrawn'));
