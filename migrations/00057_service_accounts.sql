-- +goose Up
-- An actor can own work and hold scoped Staff roles without a sign-in provider.
ALTER TABLE users ADD COLUMN noninteractive boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD CHECK (NOT noninteractive OR
    (password_digest = '' AND NOT email_verified AND email = id::text || '@service.invalid'));

-- +goose Down
DELETE FROM users WHERE noninteractive;
ALTER TABLE users DROP COLUMN noninteractive;
