-- +goose Up
-- A page lies directly in a project or folder, whose scope is scope_id, or below another page.
-- Everything below a page has its project and its scope. position orders the pages with the same
-- parent. audience_id is the nearest page, itself included, that does not inherit who may open
-- it. Without one the roles at the scope decide. The application keeps these up to date and lets
-- parent_id never lead in a circle. deletion_id marks what went to the Trash.
CREATE TABLE pages (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    scope_id uuid NOT NULL,
    parent_id uuid CHECK (parent_id <> id),
    position integer NOT NULL,
    title text NOT NULL,
    icon text NOT NULL DEFAULT '',
    visibility text NOT NULL DEFAULT 'inherited' CHECK (visibility IN ('inherited', 'private', 'restricted')),
    audience_id uuid,
    owner_id uuid REFERENCES users(id) ON DELETE SET NULL,
    deletion_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CHECK (CASE visibility WHEN 'inherited' THEN audience_id <> id ELSE audience_id IS NOT NULL AND audience_id = id END),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, scope_id) REFERENCES access_scopes (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, parent_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, audience_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX pages_place_idx ON pages (workspace_id, scope_id, position) WHERE parent_id IS NULL;
CREATE INDEX pages_scope_idx ON pages (workspace_id, scope_id);
CREATE INDEX pages_parent_idx ON pages (workspace_id, parent_id, position);
CREATE INDEX pages_audience_idx ON pages (workspace_id, audience_id);
CREATE INDEX pages_project_idx ON pages (workspace_id, project_id);
CREATE INDEX pages_owner_idx ON pages (owner_id);
CREATE INDEX pages_deletion_idx ON pages (deletion_id);

-- What the people selected for a restricted page may do there, one row for each permission.
-- Everybody selected has page.view. The end of a membership ends it.
CREATE TABLE page_people (
    page_id uuid NOT NULL,
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    permission text NOT NULL CHECK (permission IN ('page.view', 'page.comment', 'page.edit', 'page.share', 'page.delete')),
    PRIMARY KEY (page_id, user_id, permission),
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX page_people_page_idx ON page_people (workspace_id, page_id);
CREATE INDEX page_people_member_idx ON page_people (workspace_id, user_id);

-- When a member last opened a page. Only they see it.
CREATE TABLE page_visits (
    user_id uuid NOT NULL,
    page_id uuid NOT NULL,
    workspace_id uuid NOT NULL,
    opened_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, page_id),
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX page_visits_latest_idx ON page_visits (workspace_id, user_id, opened_at DESC);
CREATE INDEX page_visits_page_idx ON page_visits (workspace_id, page_id);

ALTER TABLE deletions DROP CONSTRAINT deletions_resource_kind_check;
ALTER TABLE deletions ADD CONSTRAINT deletions_resource_kind_check CHECK (resource_kind IN ('project', 'folder', 'list', 'work_item', 'page'));
ALTER TABLE pages ADD CONSTRAINT pages_deletion_fkey
    FOREIGN KEY (workspace_id, deletion_id) REFERENCES deletions (workspace_id, id);

-- Whoever may create pages can edit them, and whoever may comment elsewhere can on the pages they view.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'page.edit'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'page.create'
WHERE roles.workspace_id IS NOT NULL
ON CONFLICT DO NOTHING;
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'page.comment'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'page.view'
JOIN role_permissions AS comments ON comments.role_id = roles.id AND comments.permission = 'comment.create'
WHERE roles.workspace_id IS NOT NULL
ON CONFLICT DO NOTHING;
-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
CROSS JOIN (VALUES ('page.comment'), ('page.edit'), ('page.share'), ('page.delete')) AS added (permission)
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code knows none of these, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('page.comment', 'page.edit', 'page.share', 'page.delete');

DROP TABLE page_visits;
DROP TABLE page_people;
DROP TABLE pages;
-- What they took is gone with the pages.
DELETE FROM deletions WHERE resource_kind = 'page';
ALTER TABLE deletions DROP CONSTRAINT deletions_resource_kind_check;
ALTER TABLE deletions ADD CONSTRAINT deletions_resource_kind_check CHECK (resource_kind IN ('project', 'folder', 'list', 'work_item'));
