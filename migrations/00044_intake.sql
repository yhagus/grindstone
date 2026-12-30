-- +goose Up
-- The forms through which a project takes requests. list_id is the list for which the requests are
-- meant, and NULL once it is purged. attachments says whether requests have files. archived_at is
-- NULL while the form takes requests.
CREATE TABLE intake_forms (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    list_id uuid,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    attachments text NOT NULL DEFAULT 'none' CHECK (attachments IN ('none', 'optional', 'required')),
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, project_id, id),
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, list_id) REFERENCES project_nodes (workspace_id, id) ON DELETE SET NULL (list_id)
);
CREATE INDEX intake_forms_list_idx ON intake_forms (workspace_id, list_id);

-- The questions of a form in their order. One has a type and config of its own, like a custom field,
-- or takes both from the custom field field_id.
CREATE TABLE intake_questions (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    form_id uuid NOT NULL,
    position integer NOT NULL,
    type text CHECK (type IN ('text', 'long_text', 'select', 'number', 'date')),
    config jsonb,
    field_id uuid,
    label text NOT NULL,
    help text NOT NULL DEFAULT '',
    is_required boolean NOT NULL DEFAULT false,
    default_value jsonb,
    UNIQUE (form_id, position),
    UNIQUE (form_id, field_id),
    CONSTRAINT intake_questions_source_check CHECK (num_nonnulls(type, field_id) = 1 AND (type IS NULL) = (config IS NULL)),
    FOREIGN KEY (workspace_id, form_id) REFERENCES intake_forms (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, field_id) REFERENCES custom_fields (workspace_id, id)
);
CREATE INDEX intake_questions_field_idx ON intake_questions (workspace_id, field_id);

-- What people asked for. The names, the destination and the questions in answers are copies from the
-- moment of the request, so a later edit of the form or the list does not reach them. list_scope_id
-- is the scope that decided who reaches the list then. submitted_by is NULL once the account is gone.
-- submitted_at is NULL while the author still sends files. request_key is what the client made up for
-- the request, so that a retry finds it.
CREATE TABLE intake_requests (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    form_id uuid NOT NULL,
    form_name text NOT NULL,
    list_id uuid,
    list_name text NOT NULL,
    list_scope_id uuid NOT NULL,
    title text NOT NULL,
    answers jsonb NOT NULL,
    attachments text NOT NULL CHECK (attachments IN ('none', 'optional', 'required')),
    submitted_by uuid REFERENCES users(id) ON DELETE SET NULL,
    request_key uuid NOT NULL,
    created_at timestamptz NOT NULL,
    submitted_at timestamptz,
    UNIQUE (workspace_id, id),
    UNIQUE (workspace_id, submitted_by, request_key),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, form_id) REFERENCES intake_forms (workspace_id, project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, list_id) REFERENCES project_nodes (workspace_id, id) ON DELETE SET NULL (list_id)
);
CREATE INDEX intake_requests_queue_idx ON intake_requests (workspace_id, project_id, submitted_at DESC, id DESC) WHERE submitted_at IS NOT NULL;
CREATE INDEX intake_requests_form_idx ON intake_requests (workspace_id, form_id);
CREATE INDEX intake_requests_list_idx ON intake_requests (workspace_id, list_id);
CREATE INDEX intake_requests_submitter_idx ON intake_requests (submitted_by);
CREATE INDEX intake_requests_unfinished_idx ON intake_requests (created_at) WHERE submitted_at IS NULL;

-- Which files a request has, like work_item_attachments.
CREATE TABLE intake_request_attachments (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    request_id uuid NOT NULL,
    file_id uuid NOT NULL,
    name text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (workspace_id, request_id) REFERENCES intake_requests (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, file_id) REFERENCES stored_files (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX intake_request_attachments_request_idx ON intake_request_attachments (workspace_id, request_id);
CREATE INDEX intake_request_attachments_file_idx ON intake_request_attachments (workspace_id, file_id);
CREATE INDEX intake_request_attachments_creator_idx ON intake_request_attachments (created_by);

-- A preset that lost the permission it is recognized by was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM (VALUES ('owner', 'workspace.update', 'intake.view'), ('owner', 'workspace.update', 'intake.submit'), ('owner', 'workspace.update', 'intake.manage'),
    ('admin', 'workspace.update', 'intake.view'), ('admin', 'workspace.update', 'intake.submit'), ('admin', 'workspace.update', 'intake.manage'),
    ('member', 'work_item.create', 'intake.submit')) AS added (preset, held, permission)
JOIN roles ON roles.preset = added.preset AND roles.workspace_id IS NOT NULL
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = added.held
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know them, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('intake.view', 'intake.submit', 'intake.manage');

-- The cleanup removes the files that nothing has any more.
DROP TABLE intake_request_attachments;
DROP TABLE intake_requests;
DROP TABLE intake_questions;
DROP TABLE intake_forms;
