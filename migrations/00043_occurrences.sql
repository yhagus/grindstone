-- +goose Up
-- What became of each date on which a schedule was due: a work item, or a failure that says why
-- there is none. A schedule has one row for a date, so no date can create two work items.
-- time_zone is that of the schedule when the date was due. item_id is NULL for a failure and once
-- the work item is purged. refused_fields are the fields with which the schedule could not create
-- the work item. Somebody can repair the schedule and try a failed one again.
CREATE TABLE recurring_work_item_occurrences (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    schedule_id uuid NOT NULL,
    scheduled_at timestamptz NOT NULL,
    time_zone text NOT NULL,
    item_id uuid,
    failure text,
    refused_fields jsonb NOT NULL DEFAULT '[]',
    attempted_at timestamptz NOT NULL,
    CONSTRAINT recurring_work_item_occurrences_scheduled_at_key UNIQUE (schedule_id, scheduled_at),
    CONSTRAINT recurring_work_item_occurrences_failure_check CHECK (failure IS NULL OR item_id IS NULL),
    FOREIGN KEY (workspace_id, schedule_id) REFERENCES recurring_work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (item_id)
);
CREATE INDEX recurring_work_item_occurrences_item_idx ON recurring_work_item_occurrences (workspace_id, item_id);

-- From which schedule a work item came. The name and the date stay as they were then, also when
-- the schedule changes or goes.
CREATE TABLE work_item_schedules (
    item_id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    schedule_id uuid REFERENCES recurring_work_items (id) ON DELETE SET NULL,
    schedule_name text NOT NULL,
    scheduled_at timestamptz NOT NULL,
    time_zone text NOT NULL,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_schedules_schedule_idx ON work_item_schedules (schedule_id);

-- +goose Down
-- The work items stay, and the former code knows only the ordinary creation.
UPDATE work_item_activities SET kind = 'created' WHERE kind = 'created_by_schedule';
UPDATE notifications SET change = 'created' WHERE change = 'created_by_schedule';
DROP TABLE work_item_schedules;
DROP TABLE recurring_work_item_occurrences;
