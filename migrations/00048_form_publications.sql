-- +goose Up
-- An intake form is the third kind of resource. form_shape is what somebody with the right to publish let the
-- public see and send, as publishedFormShape in internal/data/publication.go writes it. The link is closed while
-- the form says anything else, so a migration that changes a column of intake_forms or intake_questions that is
-- part of it has to rewrite it here too. Like the token it leaves with the withdrawal. For a form audience_id is
-- its project if that was private then.
ALTER TABLE publications ADD COLUMN form_id uuid;
ALTER TABLE publications ADD COLUMN form_shape jsonb;
ALTER TABLE publications DROP CONSTRAINT publications_resource_check;
ALTER TABLE publications ADD CONSTRAINT publications_resource_check CHECK (num_nonnulls(page_id, view_id, form_id) = 1);
ALTER TABLE publications ADD CONSTRAINT publications_form_shape_check
    CHECK ((form_shape IS NOT NULL) = (form_id IS NOT NULL AND withdrawn_at IS NULL));
ALTER TABLE publications ADD CONSTRAINT publications_form_fkey
    FOREIGN KEY (workspace_id, form_id) REFERENCES intake_forms (workspace_id, id) ON DELETE CASCADE;
CREATE INDEX publications_form_idx ON publications (workspace_id, form_id);
CREATE UNIQUE INDEX publications_current_form_idx ON publications (form_id) WHERE withdrawn_at IS NULL;

-- A request without an account behind it never had an author, which is not the same as one whose author is gone.
-- draft_token is the secret with which whoever began the request sends its files and submits it. It leaves with
-- the submission.
ALTER TABLE intake_requests ADD COLUMN is_anonymous boolean NOT NULL DEFAULT false;
ALTER TABLE intake_requests ADD COLUMN draft_token text UNIQUE;
ALTER TABLE intake_requests ADD CONSTRAINT intake_requests_anonymous_check CHECK (NOT is_anonymous OR submitted_by IS NULL);
ALTER TABLE intake_requests ADD CONSTRAINT intake_requests_draft_check
    CHECK ((draft_token IS NOT NULL) = (is_anonymous AND submitted_at IS NULL));
-- Nothing else keeps the key of a request without an author apart.
CREATE UNIQUE INDEX intake_requests_anonymous_key_idx ON intake_requests (workspace_id, form_id, request_key) WHERE is_anonymous;
CREATE INDEX intake_requests_anonymous_idx ON intake_requests (form_id, created_at) WHERE is_anonymous;

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'intake.publish'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know it, in whatever role it is.
DELETE FROM role_permissions WHERE permission = 'intake.publish';

-- It takes a request without an account for one whose author is gone, and the cleanup removes those that
-- nobody submitted.
ALTER TABLE intake_requests DROP COLUMN draft_token;
ALTER TABLE intake_requests DROP COLUMN is_anonymous;

-- It knows no published forms either.
DELETE FROM publications WHERE form_id IS NOT NULL;
ALTER TABLE publications DROP COLUMN form_shape;
ALTER TABLE publications DROP COLUMN form_id;
ALTER TABLE publications ADD CONSTRAINT publications_resource_check CHECK (num_nonnulls(page_id, view_id) = 1);
