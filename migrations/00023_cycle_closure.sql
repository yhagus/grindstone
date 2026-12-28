-- +goose Up
-- The snapshots refer to a cycle together with its workspace.
ALTER TABLE cycles ADD UNIQUE (workspace_id, id);

-- What a cycle came to when somebody closed it. A closed cycle has one row, which only a
-- transfer of its unfinished work changes later. The scale is the one of the project at that
-- time, and scale_name is NULL when the project did not estimate.
CREATE TABLE cycle_snapshots (
    workspace_id uuid NOT NULL,
    cycle_id uuid PRIMARY KEY,
    closed_at timestamptz NOT NULL,
    scale_name text,
    estimate_unit text CHECK (estimate_unit IN ('POINTS', 'HOURS', 'DAYS')),
    has_amounts boolean NOT NULL,
    -- The cycle that took the unfinished work. The deletion of that cycle takes the transfer back.
    transferred_to_id uuid,
    UNIQUE (workspace_id, cycle_id),
    CHECK (transferred_to_id <> cycle_id),
    FOREIGN KEY (workspace_id, cycle_id) REFERENCES cycles (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, transferred_to_id) REFERENCES cycles (workspace_id, id) ON DELETE SET NULL (transferred_to_id)
);
-- No operation closed a cycle before. Only a rollback leaves such a row, whose facts are gone.
INSERT INTO cycle_snapshots (workspace_id, cycle_id, closed_at, has_amounts) SELECT workspace_id, id, updated_at, false FROM cycles WHERE state = 'CLOSED';
CREATE INDEX cycle_snapshots_transferred_to_idx ON cycle_snapshots (workspace_id, transferred_to_id);

-- The work items that a closed cycle had since its start, with the facts of the closure. Later
-- changes of the work item, its status, its category, its estimate or its people leave them as
-- they are, and only a purge of the work item removes a row. assignees lists {id, name} as the
-- history does, also of people who are gone since then.
CREATE TABLE cycle_snapshot_items (
    workspace_id uuid NOT NULL,
    cycle_id uuid NOT NULL,
    item_id uuid NOT NULL,
    item_key text NOT NULL,
    title text NOT NULL,
    status_name text NOT NULL,
    status_color text NOT NULL,
    category_name text NOT NULL,
    effect text NOT NULL CHECK (effect IN ('not_started', 'in_progress', 'completed', 'cancelled')),
    estimate_label text,
    estimate_amount numeric,
    assignees jsonb NOT NULL,
    -- Whether the cycle had the work item when it started, and when it was closed. One that came
    -- and went in between has neither.
    was_at_start boolean NOT NULL,
    was_at_end boolean NOT NULL,
    is_transferred boolean NOT NULL DEFAULT false,
    PRIMARY KEY (cycle_id, item_id),
    CHECK (was_at_end OR NOT is_transferred),
    FOREIGN KEY (workspace_id, cycle_id) REFERENCES cycle_snapshots (workspace_id, cycle_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX cycle_snapshot_items_item_idx ON cycle_snapshot_items (workspace_id, item_id);

-- +goose Down
DROP TABLE cycle_snapshot_items;
DROP TABLE cycle_snapshots;
ALTER TABLE cycles DROP CONSTRAINT cycles_workspace_id_id_key;
