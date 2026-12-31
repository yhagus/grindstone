-- +goose Up
-- Attempts counts claims since the last manual retry. Held and interrupted
-- deliveries returned their claim, but still have an attempt record.
ALTER TABLE outbox_events ADD COLUMN previous_attempts integer NOT NULL DEFAULT 0;
UPDATE outbox_events e
SET previous_attempts = greatest(0, e.attempts - (
    SELECT count(*) FROM job_attempts a WHERE a.event_id = e.id
    AND a.result NOT IN ('held', 'interrupted')
))
WHERE e.attempts > 0 AND e.retried_at IS NULL;

-- A worker only records the random queue task ID and operation. Its target
-- and inputs stay private. Retries of that task share a history.
CREATE TABLE maintenance_attempts (
    task_id uuid NOT NULL,
    sequence bigint GENERATED ALWAYS AS IDENTITY,
    kind text NOT NULL,
    started_at timestamptz NOT NULL DEFAULT now(),
    deadline timestamptz NOT NULL,
    finished_at timestamptz,
    result text,
    PRIMARY KEY (task_id, sequence)
);

-- Bound a missing finish by the next claim or the task deadline, including
-- when no worker survives to record the failure.
CREATE VIEW maintenance_history AS
SELECT task_id, sequence, kind, started_at,
    coalesce(finished_at, CASE WHEN stopped_at <= now() THEN stopped_at END) AS finished_at,
    coalesce(result, CASE WHEN stopped_at <= now() THEN 'lost' ELSE 'processing' END) AS result
FROM (
    SELECT *, least(deadline, lead(started_at) OVER (PARTITION BY task_id ORDER BY sequence)) AS stopped_at
    FROM maintenance_attempts
) attempts;

CREATE VIEW maintenance_jobs AS
SELECT DISTINCT ON (task_id) task_id AS id, kind,
    min(started_at) OVER (PARTITION BY task_id) AS created_at,
    coalesce(finished_at, started_at) AS updated_at,
    CASE WHEN result IN ('processing','completed') THEN result ELSE 'failed' END AS state,
    CASE WHEN result IN ('processing','completed') THEN '' ELSE result END AS outcome
FROM maintenance_history ORDER BY task_id, sequence DESC;

-- +goose Down
DROP VIEW maintenance_jobs;
DROP VIEW maintenance_history;
DROP TABLE maintenance_attempts;
ALTER TABLE outbox_events DROP COLUMN previous_attempts;
