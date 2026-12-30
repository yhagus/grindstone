-- +goose Up
-- Keep the effect of each dated status change under the rules of the closure.
-- Older closures have only a final effect. No earlier effects can be inferred reliably.
ALTER TABLE cycle_snapshot_items ADD COLUMN delivery_history jsonb;

-- +goose Down
ALTER TABLE cycle_snapshot_items DROP COLUMN delivery_history;
