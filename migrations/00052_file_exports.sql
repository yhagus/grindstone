-- +goose Up
-- The scope and kind select a history owned by one person. A workspace export
-- disappears with that membership. The outbox carries only the export ID.
CREATE TABLE file_exports (
    id uuid PRIMARY KEY,
    kind text NOT NULL,
    workspace_id uuid,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    format text NOT NULL,
    definition jsonb NOT NULL,
    state text NOT NULL CHECK (state IN ('pending', 'ready', 'failed')),
    failure text,
    object_key text UNIQUE,
    size_bytes bigint,
    created_at timestamptz NOT NULL,
    generated_at timestamptz,
    expires_at timestamptz NOT NULL,
    CONSTRAINT file_exports_kind_check CHECK ((kind = 'work-items' AND workspace_id IS NOT NULL AND format IN ('csv', 'xlsx', 'json'))
        OR (kind = 'audit' AND workspace_id IS NULL AND format IN ('csv', 'json'))),
    CHECK ((state = 'ready') = (object_key IS NOT NULL)
        AND (state = 'ready') = (size_bytes IS NOT NULL) AND (state = 'ready') = (generated_at IS NOT NULL)),
    CHECK ((state = 'failed') = (failure IS NOT NULL)),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX file_exports_history ON file_exports (user_id, kind, workspace_id, id DESC);
CREATE INDEX file_exports_expiry ON file_exports (expires_at);

-- This evidence outlives the selected records. Purging one must close the file.
CREATE TABLE file_export_contents (
    export_id uuid PRIMARY KEY REFERENCES file_exports(id) ON DELETE CASCADE,
    manifest jsonb NOT NULL
);

INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'work_item.export'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission)
SELECT id, 'audit:export' FROM roles WHERE is_system AND workspace_id IS NULL AND name = 'admin'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions WHERE permission IN ('work_item.export', 'audit:export');
DELETE FROM outbox_events WHERE kind = 'export.generate';
DROP TABLE file_export_contents;
DROP TABLE file_exports;
