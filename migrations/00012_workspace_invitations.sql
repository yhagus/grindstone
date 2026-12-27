-- +goose Up
-- Invitations of Staff users into a workspace. invitee_id is the account that
-- had the address when the invitation was issued, and nobody else can accept it.
-- It goes with that account: without an invitee it would be for the address,
-- which somebody else may hold by then.
CREATE TABLE workspace_invitations (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    email text NOT NULL,
    invitee_id uuid REFERENCES users(id) ON DELETE CASCADE,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    accepted_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    revoked_at timestamptz,
    CHECK (accepted_at IS NULL OR revoked_at IS NULL)
);
CREATE INDEX workspace_invitations_workspace_idx ON workspace_invitations (workspace_id);
CREATE INDEX workspace_invitations_email_idx ON workspace_invitations (email);
CREATE INDEX workspace_invitations_invitee_idx ON workspace_invitations (invitee_id);
CREATE INDEX workspace_invitations_created_by_idx ON workspace_invitations (created_by);
CREATE INDEX workspace_invitations_accepted_user_idx ON workspace_invitations (accepted_user_id);

-- +goose Down
DROP TABLE workspace_invitations;
