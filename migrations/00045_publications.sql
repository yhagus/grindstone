-- +goose Up
-- Whether anybody can read what members published. Nothing works without it, and it publishes nothing.
ALTER TABLE installation_settings ADD COLUMN public_sharing_enabled boolean NOT NULL DEFAULT false;

-- What members published, one row for each time. The kinds of resources have a column each, of which one is
-- set. token is the secret of the link and leaves with the withdrawal, so that no link comes back.
-- audience_id is the page that decided who may open the published one then, not whether it is there
-- still. The accounts are NULL once they are gone.
CREATE TABLE publications (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    page_id uuid,
    audience_id uuid,
    token text UNIQUE,
    published_by uuid REFERENCES users(id) ON DELETE SET NULL,
    published_at timestamptz NOT NULL,
    withdrawn_by uuid REFERENCES users(id) ON DELETE SET NULL,
    withdrawn_at timestamptz,
    CONSTRAINT publications_resource_check CHECK (num_nonnulls(page_id) = 1),
    CONSTRAINT publications_token_check CHECK ((token IS NULL) = (withdrawn_at IS NOT NULL)),
    CONSTRAINT publications_withdrawal_check CHECK (withdrawn_by IS NULL OR withdrawn_at IS NOT NULL),
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX publications_page_idx ON publications (workspace_id, page_id);
CREATE UNIQUE INDEX publications_current_page_idx ON publications (page_id) WHERE withdrawn_at IS NULL;
CREATE INDEX publications_publisher_idx ON publications (published_by);
CREATE INDEX publications_withdrawer_idx ON publications (withdrawn_by);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'page.publish'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know it, in whatever role it is.
DELETE FROM role_permissions WHERE permission = 'page.publish';

DROP TABLE publications;
ALTER TABLE installation_settings DROP COLUMN public_sharing_enabled;
