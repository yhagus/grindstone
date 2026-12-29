-- +goose Up
-- Which files a page has, like work_item_attachments. A file that several pages and templates have
-- stays until the last of them is purged.
CREATE TABLE page_attachments (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    page_id uuid NOT NULL,
    file_id uuid NOT NULL,
    name text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (workspace_id, page_id) REFERENCES pages (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, file_id) REFERENCES stored_files (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX page_attachments_page_idx ON page_attachments (workspace_id, page_id);
CREATE INDEX page_attachments_file_idx ON page_attachments (workspace_id, file_id);
CREATE INDEX page_attachments_creator_idx ON page_attachments (created_by);

-- What new pages can start with, in a project or, without one, everywhere in the workspace. content is
-- a document in the JSON form of the editor. Nobody edits it together with others, so it needs no
-- updates as page_documents does.
CREATE TABLE page_templates (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    project_id uuid,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    content jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX page_templates_project_idx ON page_templates (workspace_id, project_id);

-- The files to which the content of a template refers.
CREATE TABLE page_template_attachments (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    template_id uuid NOT NULL,
    file_id uuid NOT NULL,
    name text NOT NULL,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    FOREIGN KEY (workspace_id, template_id) REFERENCES page_templates (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, file_id) REFERENCES stored_files (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX page_template_attachments_template_idx ON page_template_attachments (workspace_id, template_id);
CREATE INDEX page_template_attachments_file_idx ON page_template_attachments (workspace_id, file_id);
CREATE INDEX page_template_attachments_creator_idx ON page_template_attachments (created_by);

-- +goose Down
-- The cleanup removes the files that nothing has any more.
DROP TABLE page_template_attachments;
DROP TABLE page_templates;
DROP TABLE page_attachments;
