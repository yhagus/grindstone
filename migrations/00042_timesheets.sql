-- +goose Up
-- A timesheet looks for the times of work in a period.
CREATE INDEX time_entry_intervals_ended_idx ON time_entry_intervals (ended_at);

-- Timesheets that members asked to have as files, gone with their membership. from_date and
-- to_date count in time_zone. project_id and person_id narrow the report, and say nothing about
-- whether there is such a project or person. people are those whom the file names, and object_key
-- is the name of its object.
CREATE TABLE timesheet_exports (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    format text NOT NULL CHECK (format IN ('csv', 'xlsx', 'pdf')),
    language text NOT NULL,
    from_date date NOT NULL,
    to_date date NOT NULL,
    time_zone text NOT NULL,
    first_weekday text NOT NULL,
    project_id uuid,
    person_id uuid,
    state text NOT NULL CHECK (state IN ('pending', 'ready', 'failed')),
    failure text,
    object_key text,
    size_bytes bigint,
    people uuid[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL,
    generated_at timestamptz,
    expires_at timestamptz NOT NULL,
    CONSTRAINT timesheet_exports_object_key_key UNIQUE (object_key),
    CONSTRAINT timesheet_exports_dates_check CHECK (to_date >= from_date),
    CONSTRAINT timesheet_exports_ready_check CHECK ((state = 'ready') = (object_key IS NOT NULL)
        AND (state = 'ready') = (size_bytes IS NOT NULL) AND (state = 'ready') = (generated_at IS NOT NULL)),
    CONSTRAINT timesheet_exports_failed_check CHECK ((state = 'failed') = (failure IS NOT NULL)),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX timesheet_exports_user_idx ON timesheet_exports (workspace_id, user_id, id DESC);
CREATE INDEX timesheet_exports_expiry_idx ON timesheet_exports (expires_at);

-- The work items in a file, with the project under which it shows them and whether it tells of
-- the time of others and of the estimate. A row outlives its work item, because whoever asks for
-- the file must still be able to see everything in it.
CREATE TABLE timesheet_export_items (
    export_id uuid NOT NULL REFERENCES timesheet_exports(id) ON DELETE CASCADE,
    item_id uuid NOT NULL,
    project_id uuid NOT NULL,
    shows_others boolean NOT NULL,
    shows_estimate boolean NOT NULL,
    PRIMARY KEY (export_id, item_id)
);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'timesheet.export'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know it, in whatever role it is.
DELETE FROM role_permissions WHERE permission = 'timesheet.export';
-- Nor does it know what to do with a file that waits for a worker.
DELETE FROM outbox_events WHERE kind = 'timesheet.generate';
-- The objects stay in the storage, where nothing names them any more.
DROP TABLE timesheet_export_items;
DROP TABLE timesheet_exports;
DROP INDEX time_entry_intervals_ended_idx;
