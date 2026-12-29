-- +goose Up
-- Schedules on which a list gets new work items. recurrence is the pattern of the dates, which
-- count in time_zone like time_of_day. next_occurrence_at is when the next work item is due. It
-- is NULL while the schedule is paused and after its last date. item_values are what the work
-- items start with, and what they name can be gone since they were stored. The schedule acts
-- with the access of responsible_id, which is NULL once the account is gone.
CREATE TABLE recurring_work_items (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    list_id uuid NOT NULL,
    name text NOT NULL,
    recurrence jsonb NOT NULL,
    time_zone text NOT NULL,
    start_date date NOT NULL,
    end_date date,
    time_of_day time NOT NULL,
    item_values jsonb NOT NULL,
    paused boolean NOT NULL DEFAULT false,
    next_occurrence_at timestamptz,
    responsible_id uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT recurring_work_items_dates_check CHECK (end_date >= start_date),
    CONSTRAINT recurring_work_items_paused_check CHECK (NOT paused OR next_occurrence_at IS NULL),
    FOREIGN KEY (workspace_id, list_id) REFERENCES project_nodes (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX recurring_work_items_list_idx ON recurring_work_items (workspace_id, list_id);
CREATE INDEX recurring_work_items_responsible_idx ON recurring_work_items (responsible_id);
CREATE INDEX recurring_work_items_due_idx ON recurring_work_items (next_occurrence_at) WHERE next_occurrence_at IS NOT NULL;

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'recurring_work_item.manage'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know it, in whatever role it is.
DELETE FROM role_permissions WHERE permission = 'recurring_work_item.manage';

DROP TABLE recurring_work_items;
