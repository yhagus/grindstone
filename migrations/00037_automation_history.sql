-- +goose Up
-- The place of the rule, which decides who may see the run and never changes. It references nothing,
-- like rule_id, and is NULL for a run whose rule was deleted before this migration.
ALTER TABLE automation_runs ADD COLUMN place_kind text CHECK (place_kind IN ('workspace', 'project', 'folder', 'list')),
    ADD COLUMN place_id uuid,
    ADD CONSTRAINT automation_runs_place_check CHECK ((place_kind IS NULL) = (place_id IS NULL));
UPDATE automation_runs AS run
SET place_kind = COALESCE(node.kind, CASE WHEN identity.project_id IS NULL THEN 'workspace' ELSE 'project' END),
    place_id = COALESCE(identity.node_id, identity.project_id, identity.workspace_id)
FROM automation_identities AS identity LEFT JOIN project_nodes AS node ON node.id = identity.node_id
WHERE identity.id = run.identity_id;

-- The attempt that took the action.
ALTER TABLE automation_run_actions ADD COLUMN attempt integer CHECK (attempt > 0);
UPDATE automation_run_actions AS action
SET attempt = COALESCE((SELECT max(number) FROM automation_run_attempts AS begun WHERE begun.run_id = action.run_id AND begun.started_at <= action.finished_at), 1);
ALTER TABLE automation_run_actions ALTER COLUMN attempt SET NOT NULL;

-- +goose Down
ALTER TABLE automation_run_actions DROP COLUMN attempt;
ALTER TABLE automation_runs DROP COLUMN place_kind, DROP COLUMN place_id;
