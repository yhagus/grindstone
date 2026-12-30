-- +goose Up
ALTER TABLE installation_settings
    ADD COLUMN email_notifications boolean NOT NULL DEFAULT true,
    ADD COLUMN push_notifications boolean NOT NULL DEFAULT true,
    ADD COLUMN trash_days integer NOT NULL DEFAULT 30 CHECK (trash_days BETWEEN 1 AND 3650),
    ADD COLUMN version_days integer NOT NULL DEFAULT 90 CHECK (version_days BETWEEN 1 AND 3650);

-- +goose Down
ALTER TABLE installation_settings
    DROP COLUMN email_notifications,
    DROP COLUMN push_notifications,
    DROP COLUMN trash_days,
    DROP COLUMN version_days;
