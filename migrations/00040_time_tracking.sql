-- +goose Up
-- A project decides whether people record the time that they spend on its work items.
ALTER TABLE projects ADD COLUMN time_tracking boolean NOT NULL DEFAULT false;

-- Work of one person on a work item, which is NULL once the account is gone. A timer is open
-- while it runs or is paused, and what somebody enters by hand is recorded from the start.
CREATE TABLE time_entries (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    description text NOT NULL,
    source text NOT NULL CHECK (source IN ('manual', 'timer')),
    state text NOT NULL CHECK (state IN ('running', 'paused', 'recorded')),
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    CONSTRAINT time_entries_manual_check CHECK (source = 'timer' OR state = 'recorded'),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX time_entries_item_idx ON time_entries (workspace_id, item_id, created_at DESC, id DESC);
CREATE INDEX time_entries_user_idx ON time_entries (user_id, workspace_id);
CREATE UNIQUE INDEX time_entries_open_key ON time_entries (item_id, user_id) WHERE state <> 'recorded';
CREATE UNIQUE INDEX time_entries_running_key ON time_entries (workspace_id, user_id) WHERE state = 'running';

-- When the person worked. Only a running timer has an interval without an end, one.
CREATE TABLE time_entry_intervals (
    entry_id uuid NOT NULL REFERENCES time_entries(id) ON DELETE CASCADE,
    started_at timestamptz NOT NULL,
    ended_at timestamptz,
    PRIMARY KEY (entry_id, started_at),
    CONSTRAINT time_entry_intervals_order_check CHECK (ended_at >= started_at)
);
CREATE UNIQUE INDEX time_entry_intervals_open_key ON time_entry_intervals (entry_id) WHERE ended_at IS NULL;

-- A preset that lost the right to create work was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'time_entry.create'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'work_item.create'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin', 'member')
ON CONFLICT DO NOTHING;
-- So does one that lost workspace.update.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
CROSS JOIN (VALUES ('time_entry.view_others'), ('time_entry.edit_others')) AS added (permission)
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know them, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('time_entry.create', 'time_entry.view_others', 'time_entry.edit_others');

DROP TABLE time_entry_intervals;
DROP TABLE time_entries;
ALTER TABLE projects DROP COLUMN time_tracking;
