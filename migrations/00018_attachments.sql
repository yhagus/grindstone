-- +goose Up
-- What the object storage holds or is about to receive for a workspace. completed_at is
-- NULL until the upload is confirmed, and so is object_key, the name of the object. Until
-- then the file keeps its room up to expires_at.
CREATE TABLE stored_files (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    size_bytes bigint NOT NULL,
    content_type text NOT NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    completed_at timestamptz,
    object_key text,
    UNIQUE (workspace_id, id),
    CONSTRAINT stored_files_object_key_key UNIQUE (object_key),
    CONSTRAINT stored_files_size_check CHECK (size_bytes > 0),
    CONSTRAINT stored_files_completed_check CHECK ((completed_at IS NULL) = (object_key IS NULL))
);
CREATE INDEX stored_files_pending_idx ON stored_files (expires_at) WHERE completed_at IS NULL;

-- Which files a work item has, under the names that people gave them. A purge of the work
-- item leaves the file without an owner. Its bytes count until they are gone too.
CREATE TABLE work_item_attachments (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    file_id uuid NOT NULL,
    name text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, file_id) REFERENCES stored_files (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_attachments_item_idx ON work_item_attachments (workspace_id, item_id);
CREATE INDEX work_item_attachments_file_idx ON work_item_attachments (workspace_id, file_id);
CREATE INDEX work_item_attachments_creator_idx ON work_item_attachments (created_by);

-- A preset that lost the right to create work was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'attachment.create'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'work_item.create'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin', 'member')
ON CONFLICT DO NOTHING;

-- Administrators can read the diagnostics of the storage before the seed runs again.
INSERT INTO role_permissions (role_id, permission)
SELECT id, 'storage:read' FROM roles WHERE is_system AND name = 'admin';

-- +goose Down
-- The former code knows neither the permissions, in whatever role they are, nor the entries.
DELETE FROM role_permissions WHERE permission IN ('attachment.create', 'storage:read');
DELETE FROM work_item_activities WHERE kind = 'attached';
-- The objects stay in the storage, where nothing names them any more.
DROP TABLE work_item_attachments;
DROP TABLE stored_files;
