-- +goose Up
-- How the statuses of a workspace count in its reports. At most one flag is set,
-- and position orders the categories of a workspace.
CREATE TABLE status_categories (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    color text NOT NULL,
    position integer NOT NULL,
    is_started boolean NOT NULL DEFAULT false,
    is_completed boolean NOT NULL DEFAULT false,
    is_cancelled boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT status_categories_name_key UNIQUE (workspace_id, name),
    CONSTRAINT status_categories_effect_check CHECK (is_started::int + is_completed::int + is_cancelled::int <= 1)
);

-- NULL until the workspace received its categories, from the seed when the
-- workspace is older than they are.
ALTER TABLE workspaces ADD COLUMN categories_seeded_at timestamptz;

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'workflow.manage'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know it, in whatever role it is.
DELETE FROM role_permissions WHERE permission = 'workflow.manage';

ALTER TABLE workspaces DROP COLUMN categories_seeded_at;
DROP TABLE status_categories;
