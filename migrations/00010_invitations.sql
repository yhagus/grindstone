-- +goose Up
-- Private invitations for new Staff users. Only the digest of a token is
-- stored. The row outlives the users it names, and accepted_user_id tells who
-- joined without proving an email address.
CREATE TABLE invitations (
    id uuid PRIMARY KEY,
    email text NOT NULL,
    digest bytea NOT NULL UNIQUE,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    accepted_at timestamptz,
    accepted_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    revoked_at timestamptz,
    CHECK (accepted_at IS NULL OR revoked_at IS NULL)
);
CREATE INDEX invitations_email_idx ON invitations (email);
CREATE INDEX invitations_created_by_idx ON invitations (created_by);
CREATE INDEX invitations_accepted_user_idx ON invitations (accepted_user_id);

-- Administrators can invite before the seed runs again.
INSERT INTO role_permissions (role_id, permission)
SELECT id, permission FROM roles,
    (VALUES ('invitations:read'), ('invitations:create'), ('invitations:revoke')) AS added (permission)
WHERE is_system AND name = 'admin';

-- +goose Down
DELETE FROM role_permissions WHERE permission IN ('invitations:read', 'invitations:create', 'invitations:revoke');
DROP TABLE invitations;
