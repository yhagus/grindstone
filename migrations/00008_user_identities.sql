-- +goose Up
-- The dashboard identities a user holds. A disabled one keeps its role
-- assignments but cannot be active in a session.
CREATE TABLE user_identities (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    identity_type text NOT NULL CHECK (identity_type IN ('administrator', 'staff')),
    enabled boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, identity_type)
);

-- Where a sign-in can come from and the identities it can activate.
CREATE TABLE sign_in_providers (
    provider text PRIMARY KEY,
    enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE sign_in_provider_identities (
    provider text NOT NULL REFERENCES sign_in_providers(provider) ON DELETE CASCADE,
    identity_type text NOT NULL CHECK (identity_type IN ('administrator', 'staff')),
    PRIMARY KEY (provider, identity_type)
);
INSERT INTO sign_in_providers (provider) VALUES ('local');
INSERT INTO sign_in_provider_identities (provider, identity_type)
VALUES ('local', 'administrator'), ('local', 'staff');

-- Who a provider's subject is here. The local subject is the user ID. An
-- email address never identifies a subject.
CREATE TABLE user_provider_links (
    provider text NOT NULL REFERENCES sign_in_providers(provider) ON DELETE CASCADE,
    subject text NOT NULL,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (provider, subject),
    UNIQUE (user_id, provider)
);
INSERT INTO user_provider_links (provider, subject, user_id)
SELECT 'local', id::text, id FROM users;

-- biz.Role.AssignedTo applies the same rule to later assignments: a role with
-- grants, or admin, belongs to administrator and any other role to staff. The
-- system role user always belongs to staff and, while it has grants, to
-- administrator too, so nobody loses a permission.
ALTER TABLE user_roles DROP CONSTRAINT user_roles_pkey;
ALTER TABLE user_roles ADD COLUMN identity_type text CHECK (identity_type IN ('administrator', 'staff'));
UPDATE user_roles SET identity_type = CASE
    WHEN roles.is_system AND roles.name = 'user' THEN 'staff'
    WHEN roles.is_system AND roles.name = 'admin' THEN 'administrator'
    WHEN EXISTS (SELECT FROM role_permissions WHERE role_id = roles.id) THEN 'administrator'
    ELSE 'staff'
END
FROM roles WHERE roles.id = user_roles.role_id;
INSERT INTO user_roles (user_id, role_id, identity_type)
SELECT user_id, role_id, 'administrator' FROM user_roles
JOIN roles ON roles.id = role_id
WHERE roles.is_system AND roles.name = 'user'
  AND EXISTS (SELECT FROM role_permissions WHERE role_permissions.role_id = roles.id);

INSERT INTO user_identities (user_id, identity_type)
SELECT DISTINCT user_id, identity_type FROM user_roles;
INSERT INTO user_identities (user_id, identity_type)
SELECT id, 'staff' FROM users
WHERE NOT EXISTS (SELECT FROM user_identities WHERE user_id = users.id);

ALTER TABLE user_roles ALTER COLUMN identity_type SET NOT NULL;
ALTER TABLE user_roles ADD PRIMARY KEY (user_id, role_id, identity_type);
ALTER TABLE user_roles ADD FOREIGN KEY (user_id, identity_type)
    REFERENCES user_identities (user_id, identity_type) ON DELETE CASCADE;

-- active_identity is NULL until a user with several choices selects one.
-- identity_generation changes with it and voids access tokens issued before.
ALTER TABLE sessions ADD COLUMN provider text NOT NULL DEFAULT 'local' REFERENCES sign_in_providers(provider) ON DELETE CASCADE;
ALTER TABLE sessions ALTER COLUMN provider DROP DEFAULT;
ALTER TABLE sessions ADD COLUMN active_identity text CHECK (active_identity IN ('administrator', 'staff'));
ALTER TABLE sessions ADD COLUMN identity_generation integer NOT NULL DEFAULT 0;
-- Signed-in users with one identity keep working without a refresh.
UPDATE sessions SET active_identity = sole.identity_type
FROM (
    SELECT user_id, min(identity_type) AS identity_type FROM user_identities
    GROUP BY user_id HAVING count(*) = 1
) AS sole
WHERE sole.user_id = sessions.user_id;

-- +goose Down
ALTER TABLE sessions DROP COLUMN identity_generation;
ALTER TABLE sessions DROP COLUMN active_identity;
ALTER TABLE sessions DROP COLUMN provider;

-- The former schema cannot disable an identity. Its roles go, so that nobody
-- regains what an Administrator took away. A user left with none can sign in
-- again, without permissions.
DELETE FROM user_roles USING user_identities AS held
WHERE held.user_id = user_roles.user_id AND held.identity_type = user_roles.identity_type AND NOT held.enabled;

-- A role held under both identities becomes one assignment again.
DELETE FROM user_roles AS staff USING user_roles AS administrator
WHERE staff.identity_type = 'staff' AND administrator.identity_type = 'administrator'
  AND administrator.user_id = staff.user_id AND administrator.role_id = staff.role_id;
ALTER TABLE user_roles DROP COLUMN identity_type;
ALTER TABLE user_roles ADD PRIMARY KEY (user_id, role_id);

DROP TABLE user_provider_links;
DROP TABLE sign_in_provider_identities;
DROP TABLE sign_in_providers;
DROP TABLE user_identities;
