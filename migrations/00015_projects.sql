-- +goose Up
-- A private project is a restricted scope, as a folder can be. trashed takes a
-- scope and its contents out of every normal operation.
ALTER TABLE access_scopes DROP CONSTRAINT access_scopes_check3;
ALTER TABLE access_scopes ADD COLUMN trashed boolean NOT NULL DEFAULT false;
ALTER TABLE access_scopes ADD CONSTRAINT access_scopes_workspace_open_check
    CHECK (kind <> 'workspace' OR NOT (restricted OR trashed));

-- A project has the ID of its scope. The lead and the default assignee are
-- members, and the end of a membership clears them. features lists objects with
-- a key and enabled, in the order of the project.
CREATE TABLE projects (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    icon text NOT NULL DEFAULT '',
    time_zone text NOT NULL,
    lead_id uuid,
    default_assignee_id uuid,
    features jsonb NOT NULL DEFAULT '[]',
    archived_at timestamptz,
    deletion_id uuid,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, id) REFERENCES access_scopes (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, lead_id) REFERENCES workspace_memberships (workspace_id, user_id)
        ON DELETE SET NULL (lead_id),
    FOREIGN KEY (workspace_id, default_assignee_id) REFERENCES workspace_memberships (workspace_id, user_id)
        ON DELETE SET NULL (default_assignee_id)
);
CREATE INDEX projects_lead_idx ON projects (workspace_id, lead_id);
CREATE INDEX projects_default_assignee_idx ON projects (workspace_id, default_assignee_id);
CREATE INDEX projects_deletion_idx ON projects (deletion_id);
CREATE INDEX projects_created_by_idx ON projects (created_by);

-- Every identifier a project has or had. A former one stays until the project is
-- gone, so that old links keep working and no other project can take it.
CREATE TABLE project_identifiers (
    workspace_id uuid NOT NULL,
    identifier text NOT NULL,
    project_id uuid NOT NULL,
    is_current boolean NOT NULL,
    PRIMARY KEY (workspace_id, identifier),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX project_identifiers_current_idx ON project_identifiers (project_id) WHERE is_current;
CREATE INDEX project_identifiers_project_idx ON project_identifiers (workspace_id, project_id);

-- The folders and lists of a project. A node without a parent is at the root,
-- and position orders all nodes with the same parent. A folder also has a scope
-- with its ID, below that of its parent folder or of the project.
CREATE TABLE project_nodes (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('folder', 'list')),
    parent_id uuid CHECK (parent_id <> id),
    position integer NOT NULL,
    name text NOT NULL,
    icon text NOT NULL DEFAULT '',
    deletion_id uuid,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    UNIQUE (project_id, id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, parent_id) REFERENCES project_nodes (project_id, id)
);
CREATE INDEX project_nodes_place_idx ON project_nodes (project_id, parent_id, position);
CREATE INDEX project_nodes_deletion_idx ON project_nodes (deletion_id);
CREATE INDEX project_nodes_created_by_idx ON project_nodes (created_by);

-- What went to the Trash together. resource_id is the project, folder or list
-- that was deleted, and deletion_id marks it and everything that went with it.
CREATE TABLE deletions (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    resource_kind text NOT NULL CHECK (resource_kind IN ('project', 'folder', 'list')),
    resource_id uuid NOT NULL,
    deleted_by uuid REFERENCES users(id) ON DELETE SET NULL,
    deleted_at timestamptz NOT NULL,
    UNIQUE (workspace_id, id),
    CHECK (resource_kind <> 'project' OR resource_id = project_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX deletions_project_idx ON deletions (workspace_id, project_id);
CREATE INDEX deletions_deleted_at_idx ON deletions (deleted_at);
CREATE INDEX deletions_deleted_by_idx ON deletions (deleted_by);
ALTER TABLE projects ADD CONSTRAINT projects_deletion_fkey
    FOREIGN KEY (workspace_id, deletion_id) REFERENCES deletions (workspace_id, id);
ALTER TABLE project_nodes ADD CONSTRAINT project_nodes_deletion_fkey
    FOREIGN KEY (workspace_id, deletion_id) REFERENCES deletions (workspace_id, id);

ALTER TABLE workspaces ADD COLUMN trash_retention_days integer NOT NULL DEFAULT 30
    CHECK (trash_retention_days BETWEEN 1 AND 3650);
-- The IDs of the projects and folders that a member left open in the sidebar.
ALTER TABLE workspace_navigations ADD COLUMN expanded_branches jsonb NOT NULL DEFAULT '[]';

-- Whoever could create or delete folders can do the same with what is new beside
-- them. A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id
JOIN (VALUES ('folder.create', 'folder.update'), ('folder.create', 'list.create'), ('folder.create', 'list.update'),
    ('folder.delete', 'list.delete')) AS added (because, permission) ON added.because = held.permission
WHERE roles.workspace_id IS NOT NULL
ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
CROSS JOIN (VALUES ('project.create'), ('project.update'), ('project.delete'), ('trash.purge')) AS added (permission)
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code knows none of these, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('project.create', 'project.update', 'project.delete',
    'folder.update', 'list.create', 'list.update', 'list.delete', 'trash.purge');

ALTER TABLE workspace_navigations DROP COLUMN expanded_branches;
ALTER TABLE workspaces DROP COLUMN trash_retention_days;

ALTER TABLE project_nodes DROP CONSTRAINT project_nodes_deletion_fkey;
ALTER TABLE projects DROP CONSTRAINT projects_deletion_fkey;
DROP TABLE deletions;
DROP TABLE project_nodes;
DROP TABLE project_identifiers;
DROP TABLE projects;

-- Projects and folders are gone, so their scopes go with the roles and
-- invitations at them.
DELETE FROM access_scopes WHERE kind <> 'workspace';
ALTER TABLE access_scopes DROP CONSTRAINT access_scopes_workspace_open_check;
ALTER TABLE access_scopes DROP COLUMN trashed;
ALTER TABLE access_scopes ADD CONSTRAINT access_scopes_check3 CHECK (kind = 'folder' OR NOT restricted);
