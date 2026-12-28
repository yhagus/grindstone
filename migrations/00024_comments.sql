-- +goose Up
-- The discussions of work items. A comment without a root starts a thread, and any other one
-- is a reply in it. The author is NULL once the account is gone, and the body is Markdown. A
-- deleted comment stays only while its thread has replies, without its text and its author.
CREATE TABLE work_item_comments (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    root_id uuid,
    author_id uuid REFERENCES users(id) ON DELETE SET NULL,
    body text NOT NULL,
    created_at timestamptz NOT NULL,
    -- Changes with the body alone.
    updated_at timestamptz NOT NULL,
    deleted_at timestamptz,
    pinned_at timestamptz,
    resolved_at timestamptz,
    resolved_by uuid REFERENCES users(id) ON DELETE SET NULL,
    UNIQUE (workspace_id, item_id, id),
    CONSTRAINT work_item_comments_reply_check CHECK (root_id IS NULL
        OR root_id <> id AND deleted_at IS NULL AND pinned_at IS NULL AND resolved_at IS NULL),
    CONSTRAINT work_item_comments_deleted_check CHECK (deleted_at IS NULL OR body = '' AND author_id IS NULL AND pinned_at IS NULL),
    CONSTRAINT work_item_comments_resolved_check CHECK (resolved_at IS NOT NULL OR resolved_by IS NULL),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id, root_id) REFERENCES work_item_comments (workspace_id, item_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_comments_threads_idx ON work_item_comments (workspace_id, item_id, (pinned_at IS NOT NULL) DESC, created_at DESC, id DESC) WHERE root_id IS NULL;
CREATE INDEX work_item_comments_replies_idx ON work_item_comments (root_id, created_at, id) WHERE root_id IS NOT NULL;
CREATE INDEX work_item_comments_author_idx ON work_item_comments (author_id);
CREATE INDEX work_item_comments_resolver_idx ON work_item_comments (resolved_by);

-- Whoever reacts chooses each reaction once.
CREATE TABLE comment_reactions (
    comment_id uuid NOT NULL REFERENCES work_item_comments(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    reaction text NOT NULL CHECK (reaction IN ('thumbs_up', 'thumbs_down', 'smile', 'celebrate', 'confused', 'heart', 'rocket', 'eyes')),
    PRIMARY KEY (comment_id, reaction, user_id)
);
CREATE INDEX comment_reactions_user_idx ON comment_reactions (user_id);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'comment.moderate'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code knows neither the permission, in whatever role it is, nor the entries.
DELETE FROM role_permissions WHERE permission = 'comment.moderate';
DELETE FROM work_item_activities WHERE kind IN ('commented', 'comment_deleted', 'thread_resolved', 'thread_reopened');
DROP TABLE comment_reactions;
DROP TABLE work_item_comments;
