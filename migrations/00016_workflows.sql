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
    UNIQUE (workspace_id, id),
    CONSTRAINT status_categories_name_key UNIQUE (workspace_id, name),
    CONSTRAINT status_categories_effect_check CHECK (is_started::int + is_completed::int + is_cancelled::int <= 1)
);

-- NULL until the workspace received its categories, from the seed when the
-- workspace is older than they are.
ALTER TABLE workspaces ADD COLUMN categories_seeded_at timestamptz;

-- What projects and lists can use together. updated_at also covers the statuses and
-- transitions. children_policy decides about completing a work item while some of its
-- sub-items are not finished.
CREATE TABLE workflows (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    children_policy text NOT NULL DEFAULT 'warn' CHECK (children_policy IN ('allow', 'warn', 'block')),
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT workflows_name_key UNIQUE (workspace_id, name)
);
CREATE INDEX workflows_created_by_idx ON workflows (created_by);

-- The stages of a workflow, which position orders. A category cannot go while a
-- status is in it.
CREATE TABLE workflow_statuses (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    workflow_id uuid NOT NULL,
    category_id uuid NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    position integer NOT NULL,
    UNIQUE (workspace_id, workflow_id, id),
    CONSTRAINT workflow_statuses_name_key UNIQUE (workflow_id, name),
    FOREIGN KEY (workspace_id, workflow_id) REFERENCES workflows (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, category_id) REFERENCES status_categories (workspace_id, id)
);
CREATE INDEX workflow_statuses_category_idx ON workflow_statuses (workspace_id, category_id);

-- The directed edges between the statuses of one workflow. Roles name them as
-- "<from_status_id>:<to_status_id>" in the target of work_item.transition, which no
-- reference protects: whatever deletes an edge deletes these grants as well.
-- requirements is a list of {id, kind, key, name}.
CREATE TABLE workflow_transitions (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    workflow_id uuid NOT NULL,
    from_status_id uuid NOT NULL,
    to_status_id uuid NOT NULL,
    requirements jsonb NOT NULL DEFAULT '[]',
    CONSTRAINT workflow_transitions_edge_key UNIQUE (workspace_id, workflow_id, from_status_id, to_status_id),
    CONSTRAINT workflow_transitions_ends_check CHECK (from_status_id <> to_status_id),
    FOREIGN KEY (workspace_id, workflow_id, from_status_id)
        REFERENCES workflow_statuses (workspace_id, workflow_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, workflow_id, to_status_id)
        REFERENCES workflow_statuses (workspace_id, workflow_id, id) ON DELETE CASCADE
);
CREATE INDEX workflow_transitions_to_idx ON workflow_transitions (workspace_id, workflow_id, to_status_id);

-- The default of a project, and what a list has instead of it. A workflow cannot
-- go while one of them names it, in the Trash too.
ALTER TABLE projects ADD COLUMN workflow_id uuid;
ALTER TABLE projects ADD CONSTRAINT projects_workflow_fkey
    FOREIGN KEY (workspace_id, workflow_id) REFERENCES workflows (workspace_id, id);
CREATE INDEX projects_workflow_idx ON projects (workspace_id, workflow_id);
ALTER TABLE project_nodes ADD COLUMN workflow_id uuid;
ALTER TABLE project_nodes ADD CONSTRAINT project_nodes_workflow_check CHECK (kind = 'list' OR workflow_id IS NULL);
ALTER TABLE project_nodes ADD CONSTRAINT project_nodes_workflow_fkey
    FOREIGN KEY (workspace_id, workflow_id) REFERENCES workflows (workspace_id, id);
CREATE INDEX project_nodes_workflow_idx ON project_nodes (workspace_id, workflow_id);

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
-- These name statuses that are about to go.
DELETE FROM role_permissions
WHERE permission = 'work_item.transition' AND target ~ '^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}:[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$';

ALTER TABLE project_nodes DROP COLUMN workflow_id;
ALTER TABLE projects DROP COLUMN workflow_id;
DROP TABLE workflow_transitions;
DROP TABLE workflow_statuses;
DROP TABLE workflows;
ALTER TABLE workspaces DROP COLUMN categories_seeded_at;
DROP TABLE status_categories;
