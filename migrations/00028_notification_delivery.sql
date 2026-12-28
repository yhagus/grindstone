-- +goose Up
-- How a member wants to hear in a workspace, gone with the membership. Somebody without a row
-- has the defaults of the application.
CREATE TABLE notification_settings (
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    -- Minutes of the day in the time zone of the member, both NULL without quiet hours. They
    -- pass midnight when they end before they begin.
    quiet_from smallint CHECK (quiet_from BETWEEN 0 AND 1439),
    quiet_until smallint CHECK (quiet_until BETWEEN 0 AND 1439),
    digest_hour smallint NOT NULL CHECK (digest_hour BETWEEN 0 AND 23),
    -- Those of the device at the last change. They count while user_preferences leaves them to
    -- the device, which a worker cannot ask.
    device_time_zone text NOT NULL,
    device_language text NOT NULL,
    -- The local day of the latest digest and the moment up to which it reaches.
    digested_on date,
    digested_until timestamptz,
    PRIMARY KEY (workspace_id, user_id),
    CONSTRAINT notification_settings_quiet_check CHECK (num_nonnulls(quiet_from, quiet_until) = 0 OR num_nonnulls(quiet_from, quiet_until) = 2 AND quiet_from <> quiet_until),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);

-- What a member chose for one group of events, in the whole workspace or for one project.
CREATE TABLE notification_choices (
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    -- NULL for the whole workspace.
    project_id uuid,
    event text NOT NULL CHECK (event IN ('assignments', 'mentions', 'replies', 'status_changes', 'due_dates', 'followed_items')),
    inbox boolean NOT NULL,
    email text NOT NULL CHECK (email IN ('off', 'immediate', 'daily')),
    push text NOT NULL CHECK (push IN ('off', 'immediate')),
    CONSTRAINT notification_choices_key UNIQUE NULLS NOT DISTINCT (workspace_id, user_id, project_id, event),
    FOREIGN KEY (workspace_id, user_id) REFERENCES notification_settings (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX notification_choices_project_idx ON notification_choices (workspace_id, project_id) WHERE project_id IS NOT NULL;

-- The browser of a session that receives notifications. The endpoint is secret: whoever knows
-- it can send to the browser.
CREATE TABLE push_subscriptions (
    session_id uuid PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
    endpoint text NOT NULL,
    -- The public key and the secret with which the browser reads its messages.
    p256dh bytea NOT NULL CHECK (octet_length(p256dh) = 65),
    auth bytea NOT NULL CHECK (octet_length(auth) = 16)
);
CREATE UNIQUE INDEX push_subscriptions_endpoint_idx ON push_subscriptions (endpoint);

-- The due date that a notification is about, which shows while the work item has it.
ALTER TABLE notifications ADD COLUMN due_date date;
-- What its recipient chose for mail when it arrived.
ALTER TABLE notifications ADD COLUMN email text NOT NULL DEFAULT 'off' CHECK (email IN ('off', 'immediate', 'daily'));
CREATE INDEX notifications_digest_idx ON notifications (workspace_id, user_id, created_at)
    WHERE email = 'daily' AND read_at IS NULL AND archived_at IS NULL;
CREATE INDEX work_items_due_idx ON work_items (due_date) WHERE due_date IS NOT NULL AND archived_at IS NULL AND deletion_id IS NULL;

-- +goose Down
DROP INDEX work_items_due_idx;
-- The former code cannot tell what these are about.
DELETE FROM notifications WHERE kind = 'due';
DELETE FROM outbox_events WHERE kind IN ('notification.mail', 'notification.digest', 'notification.push');
DROP INDEX notifications_digest_idx;
ALTER TABLE notifications DROP COLUMN email;
ALTER TABLE notifications DROP COLUMN due_date;
DROP TABLE push_subscriptions;
DROP TABLE notification_choices;
DROP TABLE notification_settings;
