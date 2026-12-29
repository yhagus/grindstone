-- +goose Up
-- One execution of an automation rule about one event. It is recorded in the transaction of the
-- event and keeps what the rule said then, so its history outlives the rule. rule_id and
-- identity_id therefore reference nothing.
CREATE TABLE automation_runs (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    rule_id uuid NOT NULL,
    rule_name text NOT NULL,
    -- automation_rules.updated_at of that moment.
    rule_revision timestamptz NOT NULL,
    identity_id uuid NOT NULL,
    definition jsonb NOT NULL,
    -- The event: an entry in the history, which goes with its work item.
    activity_id uuid NOT NULL,
    happened_at timestamptz NOT NULL,
    -- Who caused the event, or the first one of the chain. NULL once the user is deleted.
    initiator_id uuid REFERENCES users(id) ON DELETE SET NULL,
    -- The event that somebody caused themselves, and the rules that ran since, in their order.
    origin_id uuid NOT NULL,
    chain uuid[] NOT NULL DEFAULT '{}',
    state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'done', 'failed', 'skipped')),
    -- A code for why a run was skipped or gave up.
    reason text NOT NULL DEFAULT '',
    -- work_items.updated_at right after the last change of the run itself.
    item_revision timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    CONSTRAINT automation_runs_event_key UNIQUE (activity_id, rule_id),
    CONSTRAINT automation_runs_finished_check CHECK ((state = 'pending') = (finished_at IS NULL)),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX automation_runs_rule_idx ON automation_runs (workspace_id, rule_id, created_at DESC, id DESC);
CREATE INDEX automation_runs_item_idx ON automation_runs (workspace_id, item_id, created_at DESC, id DESC);
CREATE INDEX automation_runs_origin_idx ON automation_runs (origin_id);
CREATE INDEX automation_runs_initiator_idx ON automation_runs (initiator_id);

-- What became of an action, by its position in the definition from 0. It is stored in the
-- transaction of the effect, so an action without a row had none.
CREATE TABLE automation_run_actions (
    run_id uuid NOT NULL REFERENCES automation_runs(id) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0),
    state text NOT NULL CHECK (state IN ('done', 'failed')),
    reason text NOT NULL DEFAULT '',
    finished_at timestamptz NOT NULL,
    PRIMARY KEY (run_id, position)
);

-- Every time that a worker took the run up. One that was killed leaves no finished_at.
CREATE TABLE automation_run_attempts (
    run_id uuid NOT NULL REFERENCES automation_runs(id) ON DELETE CASCADE,
    number integer NOT NULL,
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    -- A code, empty for an attempt that ended the run.
    error text NOT NULL DEFAULT '',
    PRIMARY KEY (run_id, number)
);

-- The run that did it, instead of a user. The initiator is in the run. Without either the account
-- of the user was deleted.
ALTER TABLE work_item_activities ADD COLUMN automation_run_id uuid REFERENCES automation_runs(id) ON DELETE SET NULL,
    ADD CONSTRAINT work_item_activities_actor_check CHECK (num_nonnulls(actor_id, automation_run_id) <= 1);
CREATE INDEX work_item_activities_run_idx ON work_item_activities (automation_run_id) WHERE automation_run_id IS NOT NULL;
ALTER TABLE work_item_comments ADD COLUMN automation_run_id uuid REFERENCES automation_runs(id) ON DELETE SET NULL,
    ADD CONSTRAINT work_item_comments_author_check CHECK (num_nonnulls(author_id, automation_run_id) <= 1);
CREATE INDEX work_item_comments_run_idx ON work_item_comments (automation_run_id) WHERE automation_run_id IS NOT NULL;
ALTER TABLE notifications ADD COLUMN automation_run_id uuid REFERENCES automation_runs(id) ON DELETE SET NULL,
    ADD CONSTRAINT notifications_actor_check CHECK (num_nonnulls(actor_id, automation_run_id) <= 1),
    DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder', 'automation'));
CREATE INDEX notifications_run_idx ON notifications (automation_run_id) WHERE automation_run_id IS NOT NULL;

-- +goose Down
-- The former code has no words for these, and no handler for the events.
DELETE FROM notifications WHERE kind = 'automation';
DELETE FROM outbox_events WHERE kind = 'automation.run';
ALTER TABLE notifications DROP COLUMN automation_run_id,
    DROP CONSTRAINT notifications_kind_check,
    ADD CONSTRAINT notifications_kind_check CHECK (kind IN ('assigned_item', 'mention', 'reply', 'assigned_comment', 'status', 'due', 'subscribed', 'reminder'));
ALTER TABLE work_item_comments DROP COLUMN automation_run_id;
ALTER TABLE work_item_activities DROP COLUMN automation_run_id;
DROP TABLE automation_run_attempts;
DROP TABLE automation_run_actions;
DROP TABLE automation_runs;
