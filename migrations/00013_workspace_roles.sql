-- +goose Up
-- Where roles of a workspace can be assigned. The workspace has a scope with
-- its own ID, which every project and folder is below.
CREATE TABLE access_scopes (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    kind text NOT NULL CHECK (kind IN ('workspace', 'project', 'folder')),
    parent_id uuid CHECK (parent_id <> id),
    restricted boolean NOT NULL DEFAULT false,
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, parent_id) REFERENCES access_scopes (workspace_id, id),
    CHECK ((kind = 'workspace') = (id = workspace_id)),
    CHECK ((kind = 'workspace') = (parent_id IS NULL)),
    CHECK (kind = 'folder' OR NOT restricted)
);
CREATE INDEX access_scopes_parent_idx ON access_scopes (workspace_id, parent_id);
INSERT INTO access_scopes (id, workspace_id, kind) SELECT id, id, 'workspace' FROM workspaces;

-- A role without a workspace belongs to the installation. preset tells which
-- starting role it was, whatever its name is now.
ALTER TABLE roles ADD COLUMN workspace_id uuid REFERENCES workspaces(id) ON DELETE CASCADE;
ALTER TABLE roles ADD COLUMN preset text CHECK (preset IN ('owner', 'admin', 'member', 'guest'));
ALTER TABLE roles ADD CHECK (workspace_id IS NOT NULL OR preset IS NULL);
ALTER TABLE roles ADD CHECK (workspace_id IS NULL OR NOT is_system);
ALTER TABLE roles DROP CONSTRAINT roles_name_key;
ALTER TABLE roles ADD CONSTRAINT roles_name_key UNIQUE NULLS NOT DISTINCT (workspace_id, name);
ALTER TABLE roles ADD CONSTRAINT roles_preset_key UNIQUE (workspace_id, preset);
ALTER TABLE roles ADD CONSTRAINT roles_workspace_key UNIQUE (workspace_id, id);

-- Grants of the installation always cover everything. An empty target means
-- every field, otherwise it names one field or one transition.
ALTER TABLE role_permissions ADD COLUMN condition text NOT NULL DEFAULT 'ALL'
    CHECK (condition IN ('ALL', 'CREATED_BY_ME', 'ASSIGNED_TO_ME'));
ALTER TABLE role_permissions ADD COLUMN target text NOT NULL DEFAULT '';
ALTER TABLE role_permissions DROP CONSTRAINT role_permissions_pkey;
ALTER TABLE role_permissions ADD PRIMARY KEY (role_id, permission, condition, target);

-- An assignment without a scope applies to the installation. One with a scope
-- belongs to the Staff identity and ends with the membership.
ALTER TABLE user_roles ADD COLUMN workspace_id uuid;
ALTER TABLE user_roles ADD COLUMN scope_id uuid;
ALTER TABLE user_roles ADD CHECK ((workspace_id IS NULL) = (scope_id IS NULL));
ALTER TABLE user_roles ADD CHECK (workspace_id IS NULL OR identity_type = 'staff');
ALTER TABLE user_roles ADD FOREIGN KEY (workspace_id, scope_id)
    REFERENCES access_scopes (workspace_id, id) ON DELETE CASCADE;
ALTER TABLE user_roles ADD FOREIGN KEY (workspace_id, role_id)
    REFERENCES roles (workspace_id, id) ON DELETE CASCADE;
ALTER TABLE user_roles ADD FOREIGN KEY (workspace_id, user_id)
    REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE;
ALTER TABLE user_roles DROP CONSTRAINT user_roles_pkey;
ALTER TABLE user_roles ALTER COLUMN user_id SET NOT NULL;
ALTER TABLE user_roles ALTER COLUMN role_id SET NOT NULL;
ALTER TABLE user_roles ADD CONSTRAINT user_roles_assignment_key
    UNIQUE NULLS NOT DISTINCT (user_id, role_id, identity_type, scope_id);
CREATE INDEX user_roles_scope_idx ON user_roles (scope_id);
CREATE INDEX user_roles_membership_idx ON user_roles (workspace_id, user_id);

-- What an invitation confers when it is accepted. The history of a closed one
-- forgets a role that is deleted later.
ALTER TABLE workspace_invitations ADD CONSTRAINT workspace_invitations_workspace_key UNIQUE (workspace_id, id);
CREATE TABLE workspace_invitation_roles (
    invitation_id uuid NOT NULL,
    workspace_id uuid NOT NULL,
    scope_id uuid NOT NULL,
    role_id uuid NOT NULL,
    PRIMARY KEY (invitation_id, scope_id, role_id),
    FOREIGN KEY (workspace_id, invitation_id) REFERENCES workspace_invitations (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, scope_id) REFERENCES access_scopes (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, role_id) REFERENCES roles (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX workspace_invitation_roles_scope_idx ON workspace_invitation_roles (workspace_id, scope_id);
CREATE INDEX workspace_invitation_roles_role_idx ON workspace_invitation_roles (workspace_id, role_id);

-- NULL until the workspace received its presets, from the seed when the
-- workspace is older than they are.
ALTER TABLE workspaces ADD COLUMN presets_seeded_at timestamptz;

-- +goose Down
ALTER TABLE workspaces DROP COLUMN presets_seeded_at;

DROP TABLE workspace_invitation_roles;
ALTER TABLE workspace_invitations DROP CONSTRAINT workspace_invitations_workspace_key;

-- The former schema would read these as roles of the installation.
DELETE FROM user_roles WHERE workspace_id IS NOT NULL;
DELETE FROM roles WHERE workspace_id IS NOT NULL;

ALTER TABLE user_roles DROP CONSTRAINT user_roles_assignment_key;
ALTER TABLE user_roles DROP COLUMN scope_id;
ALTER TABLE user_roles DROP COLUMN workspace_id;
ALTER TABLE user_roles ADD PRIMARY KEY (user_id, role_id, identity_type);

ALTER TABLE role_permissions DROP CONSTRAINT role_permissions_pkey;
ALTER TABLE role_permissions DROP COLUMN target;
ALTER TABLE role_permissions DROP COLUMN condition;
ALTER TABLE role_permissions ADD PRIMARY KEY (role_id, permission);

ALTER TABLE roles DROP CONSTRAINT roles_name_key;
ALTER TABLE roles DROP COLUMN preset;
ALTER TABLE roles DROP COLUMN workspace_id;
ALTER TABLE roles ADD CONSTRAINT roles_name_key UNIQUE (name);

DROP TABLE access_scopes;
