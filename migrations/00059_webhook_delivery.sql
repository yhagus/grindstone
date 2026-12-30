-- +goose Up
-- A new job for each redelivery fences off stale retries of older jobs.
ALTER TABLE webhook_events ADD COLUMN job_id uuid, ADD COLUMN manual boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX webhook_events_job_idx ON webhook_events(job_id) WHERE job_id IS NOT NULL;
CREATE INDEX webhook_events_unqueued_idx ON webhook_events(id) WHERE state='pending' AND job_id IS NULL;

CREATE TABLE webhook_attempts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES webhook_events(id) ON DELETE CASCADE,
    manual boolean NOT NULL,
    started_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    outcome text NOT NULL DEFAULT 'sending',
    status_code integer NOT NULL DEFAULT 0
);
CREATE INDEX webhook_attempts_event_idx ON webhook_attempts(event_id, id);

-- +goose Down
DROP TABLE webhook_attempts;
DROP INDEX webhook_events_unqueued_idx;
ALTER TABLE webhook_events DROP COLUMN manual, DROP COLUMN job_id;
