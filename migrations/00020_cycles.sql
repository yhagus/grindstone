-- +goose Up
-- Whether the cycles of a project may overlap, and whether several can be active.
ALTER TABLE projects ADD COLUMN allows_parallel_cycles boolean NOT NULL DEFAULT false;

-- The periods for which a project plans work. The owner is a member, and the end of the
-- membership clears it. started_at is NULL while a cycle is planned. is_active is there for the
-- memberships, which copy it.
CREATE TABLE cycles (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    owner_id uuid,
    start_date date NOT NULL,
    end_date date NOT NULL,
    state text NOT NULL DEFAULT 'PLANNED' CHECK (state IN ('PLANNED', 'ACTIVE', 'CLOSED')),
    is_active boolean NOT NULL GENERATED ALWAYS AS (state = 'ACTIVE') STORED,
    started_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id, is_active),
    CONSTRAINT cycles_dates_check CHECK (end_date >= start_date),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, owner_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE SET NULL (owner_id)
);
CREATE INDEX cycles_project_idx ON cycles (workspace_id, project_id, start_date);
CREATE INDEX cycles_owner_idx ON cycles (workspace_id, owner_id);

-- Which work items a cycle has and had. A removal sets removed_at and keeps the row, and the
-- same work item can come back in another one. is_active follows the cycle, so that the
-- index below allows a work item in one active cycle only.
CREATE TABLE cycle_memberships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id uuid NOT NULL,
    cycle_id uuid NOT NULL,
    item_id uuid NOT NULL,
    is_active boolean NOT NULL,
    added_at timestamptz NOT NULL,
    added_by uuid REFERENCES users(id) ON DELETE SET NULL,
    removed_at timestamptz,
    removed_by uuid REFERENCES users(id) ON DELETE SET NULL,
    CHECK (removed_at >= added_at),
    CHECK (removed_by IS NULL OR removed_at IS NOT NULL),
    FOREIGN KEY (workspace_id, cycle_id, is_active) REFERENCES cycles (workspace_id, id, is_active) ON UPDATE CASCADE ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX cycle_memberships_open_idx ON cycle_memberships (cycle_id, item_id) WHERE removed_at IS NULL;
CREATE UNIQUE INDEX cycle_memberships_active_idx ON cycle_memberships (item_id) WHERE removed_at IS NULL AND is_active;
CREATE INDEX cycle_memberships_cycle_idx ON cycle_memberships (workspace_id, cycle_id, is_active);
CREATE INDEX cycle_memberships_item_idx ON cycle_memberships (workspace_id, item_id);
CREATE INDEX cycle_memberships_added_by_idx ON cycle_memberships (added_by);
CREATE INDEX cycle_memberships_removed_by_idx ON cycle_memberships (removed_by);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'cycle.manage'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- Every work item has a field with the key cycles from now on. A custom field that has the
-- key already gets another one, with everything that names it, or its grants, requirements
-- and saved values would be about the new field.
-- +goose StatementBegin
DO $$
DECLARE
    field record;
    fresh text;
    attempt integer;
BEGIN
    FOR field IN SELECT id, workspace_id FROM custom_fields WHERE key = 'cycles' LOOP
        fresh := 'cycles_field';
        attempt := 1;
        WHILE EXISTS (SELECT FROM custom_fields WHERE workspace_id = field.workspace_id AND key = fresh)
            OR EXISTS (SELECT FROM role_permissions JOIN roles ON roles.id = role_permissions.role_id
                WHERE roles.workspace_id = field.workspace_id AND role_permissions.target = fresh) LOOP
            attempt := attempt + 1;
            fresh := 'cycles_field_' || attempt;
        END LOOP;

        UPDATE custom_fields SET key = fresh, updated_at = GREATEST(now(), updated_at + interval '1 microsecond') WHERE id = field.id;
        -- A form of the role that somebody has open would bring the former key back.
        UPDATE roles SET updated_at = GREATEST(now(), updated_at + interval '1 microsecond')
        WHERE workspace_id = field.workspace_id AND EXISTS (SELECT FROM role_permissions
            WHERE role_id = roles.id AND permission IN ('work_item.view_field', 'work_item.edit_field') AND target = 'cycles');
        UPDATE role_permissions SET target = fresh FROM roles
        WHERE roles.id = role_permissions.role_id AND roles.workspace_id = field.workspace_id
            AND role_permissions.permission IN ('work_item.view_field', 'work_item.edit_field') AND role_permissions.target = 'cycles';
        UPDATE workflow_transitions SET requirements = (
            SELECT jsonb_agg(CASE WHEN entry ->> 'kind' = 'custom_field' AND entry ->> 'key' = 'cycles'
                THEN jsonb_set(entry, '{key}', to_jsonb(fresh)) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(requirements) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND requirements @> '[{"kind": "custom_field", "key": "cycles"}]';
        UPDATE work_item_templates SET item_values = jsonb_set(item_values #- '{fields,customFields,cycles}',
            ARRAY['fields', 'customFields', fresh], item_values #> '{fields,customFields,cycles}')
        WHERE workspace_id = field.workspace_id AND (item_values #> '{fields,customFields}') ? 'cycles';
        UPDATE work_item_drafts SET item_values = jsonb_set(item_values #- '{fields,customFields,cycles}',
            ARRAY['fields', 'customFields', fresh], item_values #> '{fields,customFields,cycles}')
        WHERE workspace_id = field.workspace_id AND (item_values #> '{fields,customFields}') ? 'cycles';
        UPDATE work_item_displays SET property_order = (
            SELECT jsonb_agg(CASE WHEN entry = '"cycles"' THEN to_jsonb(fresh) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(property_order) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND property_order ? 'cycles';
        -- Only the field of a condition or of an order reads like this. In a text the quotes are
        -- escaped. An edit that somebody has open would bring the former key back too.
        UPDATE saved_views SET definition = replace(definition::text, '"field": "cycles"', '"field": ' || to_jsonb(fresh)::text)::jsonb,
            updated_at = GREATEST(now(), updated_at + interval '1 microsecond')
        WHERE workspace_id = field.workspace_id AND (definition::text LIKE '%"field": "cycles"%' OR definition ->> 'groupBy' = 'cycles'
            OR definition -> 'properties' ? 'cycles' OR definition #> '{options,spreadsheet,columnWidths}' ? 'cycles');
        UPDATE saved_views SET definition = jsonb_set(definition, '{groupBy}', to_jsonb(fresh))
        WHERE workspace_id = field.workspace_id AND definition ->> 'groupBy' = 'cycles';
        UPDATE saved_views SET definition = jsonb_set(definition, '{properties}', (
            SELECT jsonb_agg(CASE WHEN entry = '"cycles"' THEN to_jsonb(fresh) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(definition -> 'properties') WITH ORDINALITY AS listed (entry, place)))
        WHERE workspace_id = field.workspace_id AND definition -> 'properties' ? 'cycles';
        UPDATE saved_views SET definition = jsonb_set(definition #- '{options,spreadsheet,columnWidths,cycles}',
            ARRAY['options', 'spreadsheet', 'columnWidths', fresh], definition #> '{options,spreadsheet,columnWidths,cycles}')
        WHERE workspace_id = field.workspace_id AND definition #> '{options,spreadsheet,columnWidths}' ? 'cycles';
        UPDATE work_item_activities SET changes = (
            SELECT jsonb_agg(CASE WHEN entry ->> 'fieldId' = field.id::text
                THEN jsonb_set(entry, '{field}', to_jsonb(fresh)) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(changes) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND field.id::text = ANY (fields);
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down
-- The former code does not know the permission, in whatever role it is, and would take the
-- others for grants of a custom field.
DELETE FROM role_permissions WHERE permission = 'cycle.manage'
    OR permission IN ('work_item.view_field', 'work_item.edit_field') AND target = 'cycles';

DROP TABLE cycle_memberships;
DROP TABLE cycles;
ALTER TABLE projects DROP COLUMN allows_parallel_cycles;
