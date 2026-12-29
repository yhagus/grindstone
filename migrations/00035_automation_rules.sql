-- +goose Up
-- Who carries out the actions of an automation rule, instead of a user. Its place is where its
-- grants count: the whole workspace, or a project, or the folder or list node_id. A list has no
-- scope of its own, so the grants of a list rule count in that list alone. Deleting the
-- identity deletes its rule.
CREATE TABLE automation_identities (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    project_id uuid,
    node_id uuid,
    name text NOT NULL,
    UNIQUE (workspace_id, id),
    CONSTRAINT automation_identities_place_check CHECK (num_nonnulls(project_id, node_id) <= 1),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, node_id) REFERENCES project_nodes (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX automation_identities_project_idx ON automation_identities (workspace_id, project_id);
CREATE INDEX automation_identities_node_idx ON automation_identities (workspace_id, node_id);

-- What an identity may do, in the form of role_permissions. It creates no work item and gets
-- none assigned, so its grants have no narrower condition.
CREATE TABLE automation_grants (
    identity_id uuid NOT NULL REFERENCES automation_identities(id) ON DELETE CASCADE,
    permission text NOT NULL,
    condition text NOT NULL DEFAULT 'ALL' CHECK (condition = 'ALL'),
    target text NOT NULL DEFAULT '',
    PRIMARY KEY (identity_id, permission, condition, target)
);

-- definition holds the trigger, the filter, the ordered actions and the time zone. What it
-- names can be gone since it was stored.
CREATE TABLE automation_rules (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    identity_id uuid NOT NULL UNIQUE,
    enabled boolean NOT NULL DEFAULT false,
    definition jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, identity_id) REFERENCES automation_identities (workspace_id, id) ON DELETE CASCADE
);

-- The branches below the place of a rule where it does nothing.
CREATE TABLE automation_exclusions (
    rule_id uuid NOT NULL,
    workspace_id uuid NOT NULL,
    project_id uuid,
    node_id uuid,
    CONSTRAINT automation_exclusions_place_key UNIQUE NULLS NOT DISTINCT (rule_id, project_id, node_id),
    CONSTRAINT automation_exclusions_place_check CHECK (num_nonnulls(project_id, node_id) = 1),
    FOREIGN KEY (workspace_id, rule_id) REFERENCES automation_rules (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, node_id) REFERENCES project_nodes (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX automation_exclusions_rule_idx ON automation_exclusions (workspace_id, rule_id);
CREATE INDEX automation_exclusions_project_idx ON automation_exclusions (workspace_id, project_id);
CREATE INDEX automation_exclusions_node_idx ON automation_exclusions (workspace_id, node_id);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
CROSS JOIN (VALUES ('automation.view'), ('automation.manage')) AS added (permission)
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know the permissions, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('automation.view', 'automation.manage');
DROP TABLE automation_exclusions;
DROP TABLE automation_rules;
DROP TABLE automation_grants;
DROP TABLE automation_identities;
