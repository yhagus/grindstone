-- +goose Up
ALTER TABLE outbox_events
    DROP CONSTRAINT outbox_events_state_check,
    DROP CONSTRAINT outbox_events_check,
    ADD CONSTRAINT outbox_events_state_check CHECK (state IN ('pending', 'queued', 'processing', 'delivered', 'expired', 'failed', 'cancelled')),
    ADD CONSTRAINT outbox_events_check CHECK (payload IS NOT NULL OR state IN ('delivered', 'expired', 'failed', 'cancelled')),
    ADD COLUMN retried_at timestamptz;
CREATE INDEX outbox_events_recent ON outbox_events (created_at DESC, id DESC);

CREATE TABLE job_attempts (
    event_id uuid NOT NULL REFERENCES outbox_events(id) ON DELETE CASCADE,
    sequence bigint GENERATED ALWAYS AS IDENTITY,
    started_at timestamptz NOT NULL,
    finished_at timestamptz,
    result text NOT NULL,
    manual boolean NOT NULL,
    PRIMARY KEY (event_id, sequence)
);

-- A lost worker cannot record its own outcome. Closing its attempt on the
-- next claim or dispatch also covers a worker killed after the effect.
-- +goose StatementBegin
CREATE FUNCTION record_job_attempt() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.state = 'processing' THEN
        UPDATE job_attempts
        SET finished_at = NEW.updated_at,
            result = CASE
                WHEN NEW.state IN ('processing', 'queued') THEN 'lost'
                WHEN NEW.state = 'delivered' THEN 'completed'
                WHEN NEW.last_error IS NULL THEN 'held'
                ELSE NEW.last_error END
        WHERE event_id = NEW.id AND finished_at IS NULL;
    END IF;
    IF NEW.state = 'processing' THEN
        INSERT INTO job_attempts (event_id, started_at, result, manual)
        VALUES (NEW.id, NEW.updated_at, 'processing', NEW.retried_at IS NOT NULL AND NEW.attempts = 1);
    END IF;
    RETURN NULL;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER job_attempt AFTER UPDATE OF state ON outbox_events
    FOR EACH ROW EXECUTE FUNCTION record_job_attempt();

-- +goose Down
DROP TRIGGER job_attempt ON outbox_events;
DROP FUNCTION record_job_attempt();
DROP TABLE job_attempts;
DROP INDEX outbox_events_recent;
UPDATE outbox_events SET state = 'expired', last_error = 'cancelled' WHERE state = 'cancelled';
UPDATE outbox_events SET payload = NULL WHERE state = 'failed';
ALTER TABLE outbox_events
    DROP COLUMN retried_at,
    DROP CONSTRAINT outbox_events_state_check,
    DROP CONSTRAINT outbox_events_check,
    ADD CONSTRAINT outbox_events_state_check CHECK (state IN ('pending', 'queued', 'processing', 'delivered', 'expired', 'failed')),
    ADD CONSTRAINT outbox_events_check CHECK (payload IS NOT NULL OR state IN ('delivered', 'expired', 'failed'));
