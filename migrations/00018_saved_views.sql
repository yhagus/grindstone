-- +goose Up
-- The tabs over the work items of the whole workspace, or of a project, or of the folder or
-- list node_id. A view is personal while personal_to names its owner, and ends with their
-- membership then. A shared one stays, and loses its owner with the account. What definition
-- names can be gone since it was stored.
CREATE TABLE saved_views (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    project_id uuid,
    node_id uuid,
    owner_id uuid REFERENCES users(id) ON DELETE SET NULL,
    personal_to uuid,
    name text NOT NULL,
    layout text NOT NULL,
    definition jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT saved_views_place_check CHECK (num_nonnulls(project_id, node_id) <= 1),
    CONSTRAINT saved_views_personal_check CHECK (personal_to = owner_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, node_id) REFERENCES project_nodes (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, personal_to) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX saved_views_project_idx ON saved_views (workspace_id, project_id);
CREATE INDEX saved_views_node_idx ON saved_views (workspace_id, node_id);
CREATE INDEX saved_views_owner_idx ON saved_views (owner_id);
CREATE INDEX saved_views_personal_idx ON saved_views (workspace_id, personal_to);

-- How a member arranged the tabs of one place, gone with the membership. view_ids lists IDs,
-- also of views that are gone.
CREATE TABLE saved_view_orders (
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    project_id uuid,
    node_id uuid,
    view_ids jsonb NOT NULL,
    CONSTRAINT saved_view_orders_place_key UNIQUE NULLS NOT DISTINCT (workspace_id, user_id, project_id, node_id),
    CONSTRAINT saved_view_orders_place_check CHECK (num_nonnulls(project_id, node_id) <= 1),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, node_id) REFERENCES project_nodes (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX saved_view_orders_project_idx ON saved_view_orders (workspace_id, project_id);
CREATE INDEX saved_view_orders_node_idx ON saved_view_orders (workspace_id, node_id);

-- +goose Down
DROP TABLE saved_view_orders;
DROP TABLE saved_views;
