-- +goose Up
CREATE TABLE reporting_dashboards (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    name text NOT NULL,
    scope text NOT NULL CHECK (scope IN ('personal', 'workspace', 'project')),
    project_id uuid,
    revision integer NOT NULL CHECK (revision > 0),
    widgets jsonb NOT NULL,
    CHECK ((scope = 'project') = (project_id IS NOT NULL)),
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, owner_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX reporting_dashboards_owner ON reporting_dashboards (workspace_id, owner_id);

-- +goose Down
DROP TABLE reporting_dashboards;
