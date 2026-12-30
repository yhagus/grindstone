-- +goose Up
-- So that a publication can name its view together with the workspace.
ALTER TABLE saved_views ADD CONSTRAINT saved_views_workspace_id_key UNIQUE (workspace_id, id);

-- A saved view is the second kind of resource. view_layout and view_definition are what somebody with the right to
-- publish let the public see. The link is closed while saved_views says anything else, so a migration
-- that rewrites a definition there has to rewrite it here too. Like the token they leave with the withdrawal.
-- For a view audience_id is the private project or restricted folder that decided who could open it then.
ALTER TABLE publications ADD COLUMN view_id uuid;
ALTER TABLE publications ADD COLUMN view_layout text;
ALTER TABLE publications ADD COLUMN view_definition jsonb;
ALTER TABLE publications DROP CONSTRAINT publications_resource_check;
ALTER TABLE publications ADD CONSTRAINT publications_resource_check CHECK (num_nonnulls(page_id, view_id) = 1);
ALTER TABLE publications ADD CONSTRAINT publications_view_layout_check
    CHECK ((view_layout IS NOT NULL) = (view_id IS NOT NULL AND withdrawn_at IS NULL));
ALTER TABLE publications ADD CONSTRAINT publications_view_definition_check
    CHECK ((view_definition IS NOT NULL) = (view_id IS NOT NULL AND withdrawn_at IS NULL));
ALTER TABLE publications ADD CONSTRAINT publications_view_fkey
    FOREIGN KEY (workspace_id, view_id) REFERENCES saved_views (workspace_id, id) ON DELETE CASCADE;
CREATE INDEX publications_view_idx ON publications (workspace_id, view_id);
CREATE UNIQUE INDEX publications_current_view_idx ON publications (view_id) WHERE withdrawn_at IS NULL;

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'view.publish'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know it, in whatever role it is.
DELETE FROM role_permissions WHERE permission = 'view.publish';

-- It knows no published views either.
DELETE FROM publications WHERE view_id IS NOT NULL;
ALTER TABLE publications DROP COLUMN view_definition;
ALTER TABLE publications DROP COLUMN view_layout;
ALTER TABLE publications DROP COLUMN view_id;
ALTER TABLE publications ADD CONSTRAINT publications_resource_check CHECK (num_nonnulls(page_id) = 1);
ALTER TABLE saved_views DROP CONSTRAINT saved_views_workspace_id_key;
