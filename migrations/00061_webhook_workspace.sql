-- +goose Up
ALTER TABLE webhooks ADD CONSTRAINT webhooks_workspace_id_unique UNIQUE (workspace_id, id);
ALTER TABLE webhook_events
    DROP CONSTRAINT webhook_events_webhook_id_fkey,
    ADD CONSTRAINT webhook_events_workspace_hook FOREIGN KEY (workspace_id, webhook_id)
        REFERENCES webhooks (workspace_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT webhook_events_workspace_id_unique UNIQUE (workspace_id, id);

ALTER TABLE webhook_attempts ADD COLUMN workspace_id uuid;
UPDATE webhook_attempts AS attempt SET workspace_id = event.workspace_id
FROM webhook_events AS event WHERE event.id = attempt.event_id;
ALTER TABLE webhook_attempts
    ALTER COLUMN workspace_id SET NOT NULL,
    DROP CONSTRAINT webhook_attempts_event_id_fkey,
    ADD CONSTRAINT webhook_attempts_workspace_event FOREIGN KEY (workspace_id, event_id)
        REFERENCES webhook_events (workspace_id, id) ON DELETE CASCADE;

CREATE INDEX webhook_events_runs_idx ON webhook_events(webhook_id, id DESC) WHERE event_group = 'automation';

-- +goose Down
DROP INDEX webhook_events_runs_idx;
ALTER TABLE webhook_attempts
    DROP CONSTRAINT webhook_attempts_workspace_event,
    DROP COLUMN workspace_id,
    ADD FOREIGN KEY (event_id) REFERENCES webhook_events(id) ON DELETE CASCADE;
ALTER TABLE webhook_events
    DROP CONSTRAINT webhook_events_workspace_id_unique,
    DROP CONSTRAINT webhook_events_workspace_hook,
    ADD FOREIGN KEY (webhook_id) REFERENCES webhooks(id) ON DELETE CASCADE;
ALTER TABLE webhooks DROP CONSTRAINT webhooks_workspace_id_unique;
