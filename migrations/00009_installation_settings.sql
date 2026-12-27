-- +goose Up
-- What an Administrator decides for the whole installation, in its only row.
-- approved_domains keeps its entries while another registration mode applies.
CREATE TABLE installation_settings (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    registration_mode text NOT NULL DEFAULT 'invitation_only'
        CHECK (registration_mode IN ('invitation_only', 'open', 'approved_domains')),
    approved_domains text[] NOT NULL DEFAULT '{}',
    local_sign_in_enabled boolean NOT NULL DEFAULT true
);
INSERT INTO installation_settings DEFAULT VALUES;

-- Administrators can change the settings before the seed runs again.
INSERT INTO role_permissions (role_id, permission)
SELECT id, permission FROM roles, (VALUES ('settings:read'), ('settings:update')) AS added (permission)
WHERE is_system AND name = 'admin';

-- +goose Down
DELETE FROM role_permissions WHERE permission IN ('settings:read', 'settings:update');
DROP TABLE installation_settings;
