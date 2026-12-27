-- +goose Up
CREATE TABLE workspaces (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    owner_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX workspaces_owner_idx ON workspaces (owner_id);

CREATE TABLE workspace_memberships (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, user_id)
);
CREATE INDEX workspace_memberships_user_idx ON workspace_memberships (user_id);

-- The owner is always a member. The check waits for the end of the transaction,
-- because a workspace and its first membership refer to each other.
ALTER TABLE workspaces ADD CONSTRAINT workspaces_owner_membership_fkey FOREIGN KEY (id, owner_id)
    REFERENCES workspace_memberships (workspace_id, user_id) DEFERRABLE INITIALLY DEFERRED;

-- Every address a workspace has or had. A former one stays, so that old links
-- keep working and no other workspace can take it.
CREATE TABLE workspace_slugs (
    slug text PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    is_current boolean NOT NULL
);
CREATE UNIQUE INDEX workspace_slugs_current_idx ON workspace_slugs (workspace_id) WHERE is_current;

-- Administrators can create workspaces before the seed runs again.
INSERT INTO role_permissions (role_id, permission)
SELECT id, permission FROM roles, (VALUES ('workspaces:read'), ('workspaces:create')) AS added (permission)
WHERE is_system AND name = 'admin';

-- +goose Down
DELETE FROM role_permissions WHERE permission IN ('workspaces:read', 'workspaces:create');
ALTER TABLE workspaces DROP CONSTRAINT workspaces_owner_membership_fkey;
DROP TABLE workspace_slugs;
DROP TABLE workspace_memberships;
DROP TABLE workspaces;
