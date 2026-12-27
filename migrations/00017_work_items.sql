-- +goose Up
-- What kinds of work the items of a workspace can be. position orders them.
CREATE TABLE work_item_types (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    icon text NOT NULL DEFAULT '',
    color text NOT NULL,
    description text NOT NULL DEFAULT '',
    position integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT work_item_types_name_key UNIQUE (workspace_id, name)
);

-- How urgent the items of a workspace can be. position is the rank, and the lowest
-- is the most urgent.
CREATE TABLE work_item_priorities (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    icon text NOT NULL DEFAULT '',
    color text NOT NULL,
    position integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT work_item_priorities_name_key UNIQUE (workspace_id, name)
);

-- NULL until the workspace received its types and priorities, from the seed when the
-- workspace is older than they are.
ALTER TABLE workspaces ADD COLUMN work_item_catalogs_seeded_at timestamptz;

-- A project offers every type, also later ones, unless restricts_types is set. Then it
-- offers those in project_work_item_types, at least one.
ALTER TABLE projects ADD COLUMN restricts_types boolean NOT NULL DEFAULT false;
CREATE TABLE project_work_item_types (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    type_id uuid NOT NULL,
    PRIMARY KEY (workspace_id, project_id, type_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, type_id) REFERENCES work_item_types (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX project_work_item_types_type_idx ON project_work_item_types (workspace_id, type_id);

CREATE TABLE project_labels (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, project_id, id),
    CONSTRAINT project_labels_name_key UNIQUE (project_id, name),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);

-- What the work items of a workspace can have besides their standard fields. key names
-- the field in grants, requirements and values, and config holds what the type leaves
-- open, so another field needs no migration.
CREATE TABLE custom_fields (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    key text NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    type text NOT NULL,
    config jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT custom_fields_key_key UNIQUE (workspace_id, key)
);

-- What a project, or a list when list_id is not NULL, decides about a custom field. For
-- its field the entry of a list wins over that of its project. default_value is the JSON
-- of a value, or NULL for none.
CREATE TABLE field_activations (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    field_id uuid NOT NULL,
    project_id uuid NOT NULL,
    list_id uuid,
    is_enabled boolean NOT NULL,
    is_required boolean NOT NULL,
    default_value jsonb,
    position integer NOT NULL,
    CONSTRAINT field_activations_place_key UNIQUE NULLS NOT DISTINCT (project_id, list_id, field_id),
    FOREIGN KEY (workspace_id, field_id) REFERENCES custom_fields (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, list_id) REFERENCES project_nodes (project_id, id) ON DELETE CASCADE
);
CREATE INDEX field_activations_field_idx ON field_activations (workspace_id, field_id);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
CROSS JOIN (VALUES ('work_item.configure'), ('field.manage')) AS added (permission)
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know them, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('work_item.configure', 'field.manage');

DROP TABLE field_activations;
DROP TABLE custom_fields;
DROP TABLE project_labels;
DROP TABLE project_work_item_types;
ALTER TABLE projects DROP COLUMN restricts_types;
ALTER TABLE workspaces DROP COLUMN work_item_catalogs_seeded_at;
DROP TABLE work_item_priorities;
DROP TABLE work_item_types;
