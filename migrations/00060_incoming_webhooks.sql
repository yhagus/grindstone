-- +goose Up
-- Only the current binding can enqueue or continue a run. Replacing it changes its ID.
CREATE TABLE incoming_webhooks (
    rule_id uuid PRIMARY KEY,
    id uuid NOT NULL UNIQUE,
    workspace_id uuid NOT NULL,
    identity_id uuid NOT NULL,
    item_id uuid NOT NULL,
    digest bytea NOT NULL,
    FOREIGN KEY (workspace_id, rule_id) REFERENCES automation_rules(workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, identity_id) REFERENCES automation_identities(workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items(workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX incoming_webhooks_item_idx ON incoming_webhooks(workspace_id, item_id);
-- Keep the receipt with its effects even when the credential is replaced or revoked.
ALTER TABLE automation_runs
    ADD COLUMN incoming_id uuid,
    ADD COLUMN incoming_event_id uuid,
    ADD CONSTRAINT incoming_receipt CHECK ((incoming_id IS NULL) = (incoming_event_id IS NULL));
CREATE UNIQUE INDEX incoming_once ON automation_runs(rule_id, incoming_event_id) WHERE incoming_event_id IS NOT NULL;

-- +goose Down
DELETE FROM automation_identities WHERE id IN (
    SELECT identity_id FROM automation_rules WHERE definition->'trigger'->>'kind' = 'webhook.received'
);
ALTER TABLE automation_runs DROP COLUMN incoming_id, DROP COLUMN incoming_event_id;
DROP TABLE incoming_webhooks;
