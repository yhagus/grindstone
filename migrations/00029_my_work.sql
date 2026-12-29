-- +goose Up
-- Who assigned somebody, NULL when nobody knows. It outlives the membership of that person.
ALTER TABLE work_item_assignees ADD COLUMN assigned_by uuid REFERENCES users(id) ON DELETE SET NULL;

-- The latest entry in the history that added the assignee tells who did it.
UPDATE work_item_assignees AS assignee SET assigned_by = added.actor_id
FROM (
    SELECT DISTINCT ON (activity.item_id, person.entry ->> 'id') activity.item_id, person.entry ->> 'id' AS user_id, activity.actor_id
    FROM work_item_activities AS activity
    CROSS JOIN LATERAL jsonb_array_elements(activity.changes) AS change(entry)
    CROSS JOIN LATERAL jsonb_array_elements(CASE jsonb_typeof(change.entry -> 'after') WHEN 'array' THEN change.entry -> 'after' ELSE '[]' END) AS person(entry)
    WHERE 'assignees' = ANY(activity.fields) AND change.entry ->> 'field' = 'assignees'
        AND (change.entry -> 'before' @> jsonb_build_array(jsonb_build_object('id', person.entry -> 'id'))) IS NOT TRUE
    ORDER BY activity.item_id, person.entry ->> 'id', activity.at DESC, activity.id DESC
) AS added
WHERE added.item_id = assignee.item_id AND added.user_id = assignee.user_id::text;

CREATE INDEX work_item_assignees_assigner_idx ON work_item_assignees (assigned_by, workspace_id);

-- My Work is a place for views beside the workspace, its projects, folders and lists. Each
-- member has their own there, and nobody shares one.
ALTER TABLE saved_views ADD COLUMN in_my_work boolean NOT NULL DEFAULT false;
ALTER TABLE saved_views DROP CONSTRAINT saved_views_place_check;
ALTER TABLE saved_views ADD CONSTRAINT saved_views_place_check CHECK (num_nonnulls(project_id, node_id) + in_my_work::integer <= 1);
ALTER TABLE saved_views ADD CONSTRAINT saved_views_my_work_check CHECK (NOT in_my_work OR personal_to IS NOT NULL);

ALTER TABLE saved_view_orders ADD COLUMN in_my_work boolean NOT NULL DEFAULT false;
ALTER TABLE saved_view_orders DROP CONSTRAINT saved_view_orders_place_check;
ALTER TABLE saved_view_orders ADD CONSTRAINT saved_view_orders_place_check CHECK (num_nonnulls(project_id, node_id) + in_my_work::integer <= 1);
ALTER TABLE saved_view_orders DROP CONSTRAINT saved_view_orders_place_key;
ALTER TABLE saved_view_orders ADD CONSTRAINT saved_view_orders_place_key UNIQUE NULLS NOT DISTINCT (workspace_id, user_id, project_id, node_id, in_my_work);

-- +goose Down
-- The former version would show these in the whole workspace.
DELETE FROM saved_view_orders WHERE in_my_work;
ALTER TABLE saved_view_orders DROP CONSTRAINT saved_view_orders_place_key;
ALTER TABLE saved_view_orders DROP CONSTRAINT saved_view_orders_place_check;
ALTER TABLE saved_view_orders DROP COLUMN in_my_work;
ALTER TABLE saved_view_orders ADD CONSTRAINT saved_view_orders_place_check CHECK (num_nonnulls(project_id, node_id) <= 1);
ALTER TABLE saved_view_orders ADD CONSTRAINT saved_view_orders_place_key UNIQUE NULLS NOT DISTINCT (workspace_id, user_id, project_id, node_id);

DELETE FROM saved_views WHERE in_my_work;
ALTER TABLE saved_views DROP CONSTRAINT saved_views_my_work_check;
ALTER TABLE saved_views DROP CONSTRAINT saved_views_place_check;
ALTER TABLE saved_views DROP COLUMN in_my_work;
ALTER TABLE saved_views ADD CONSTRAINT saved_views_place_check CHECK (num_nonnulls(project_id, node_id) <= 1);

ALTER TABLE work_item_assignees DROP COLUMN assigned_by;
