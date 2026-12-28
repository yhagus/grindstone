-- +goose Up
-- What the projects of a workspace can estimate work with. kind tells the unit and never
-- changes. position orders them.
CREATE TABLE estimation_scales (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('FIBONACCI', 'LINEAR', 'T_SHIRT', 'HOURS', 'DAYS', 'CUSTOM')),
    position integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT estimation_scales_name_key UNIQUE (workspace_id, name)
);

-- The values of a scale in their order. amount is what sums count, and NULL in every value of
-- a scale without amounts. The labels are compared at the end of a statement, so that one can
-- exchange them.
CREATE TABLE estimation_values (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    scale_id uuid NOT NULL,
    label text NOT NULL,
    amount numeric CHECK (amount >= 0),
    position integer NOT NULL,
    UNIQUE (workspace_id, scale_id, id),
    CONSTRAINT estimation_values_label_key UNIQUE (scale_id, label) DEFERRABLE,
    FOREIGN KEY (workspace_id, scale_id) REFERENCES estimation_scales (workspace_id, id) ON DELETE CASCADE
);

-- NULL until the workspace received its scales, from the seed when the workspace is older
-- than they are.
ALTER TABLE workspaces ADD COLUMN estimation_scales_seeded_at timestamptz;

-- NULL while the project does not estimate.
ALTER TABLE projects ADD COLUMN estimation_scale_id uuid;
ALTER TABLE projects ADD CONSTRAINT projects_estimation_scale_fkey
    FOREIGN KEY (workspace_id, estimation_scale_id) REFERENCES estimation_scales (workspace_id, id);
CREATE INDEX projects_estimation_scale_idx ON projects (workspace_id, estimation_scale_id);

-- The estimate of a work item in each scale that its project had. Only the one in the present
-- scale of the project counts, and the others wait until the project has theirs again.
CREATE TABLE work_item_estimates (
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    scale_id uuid NOT NULL,
    value_id uuid NOT NULL,
    PRIMARY KEY (item_id, scale_id),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, scale_id, value_id) REFERENCES estimation_values (workspace_id, scale_id, id)
);
CREATE INDEX work_item_estimates_value_idx ON work_item_estimates (workspace_id, scale_id, value_id);

-- Every work item has a field with the key estimate from now on. A custom field that has the
-- key already gets another one, with everything that names it, or its grants, requirements
-- and saved values would be about the new field.
-- +goose StatementBegin
DO $$
DECLARE
    field record;
    fresh text;
    attempt integer;
BEGIN
    FOR field IN SELECT id, workspace_id FROM custom_fields WHERE key = 'estimate' LOOP
        fresh := 'estimate_field';
        attempt := 1;
        WHILE EXISTS (SELECT FROM custom_fields WHERE workspace_id = field.workspace_id AND key = fresh)
            OR EXISTS (SELECT FROM role_permissions JOIN roles ON roles.id = role_permissions.role_id
                WHERE roles.workspace_id = field.workspace_id AND role_permissions.target = fresh) LOOP
            attempt := attempt + 1;
            fresh := 'estimate_field_' || attempt;
        END LOOP;

        UPDATE custom_fields SET key = fresh, updated_at = GREATEST(now(), updated_at + interval '1 microsecond') WHERE id = field.id;
        -- A form of the role that somebody has open would bring the former key back.
        UPDATE roles SET updated_at = GREATEST(now(), updated_at + interval '1 microsecond')
        WHERE workspace_id = field.workspace_id AND EXISTS (SELECT FROM role_permissions
            WHERE role_id = roles.id AND permission IN ('work_item.view_field', 'work_item.edit_field') AND target = 'estimate');
        UPDATE role_permissions SET target = fresh FROM roles
        WHERE roles.id = role_permissions.role_id AND roles.workspace_id = field.workspace_id
            AND role_permissions.permission IN ('work_item.view_field', 'work_item.edit_field') AND role_permissions.target = 'estimate';
        UPDATE workflow_transitions SET requirements = (
            SELECT jsonb_agg(CASE WHEN entry ->> 'kind' = 'custom_field' AND entry ->> 'key' = 'estimate'
                THEN jsonb_set(entry, '{key}', to_jsonb(fresh)) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(requirements) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND requirements @> '[{"kind": "custom_field", "key": "estimate"}]';
        UPDATE work_item_templates SET item_values = jsonb_set(item_values #- '{fields,customFields,estimate}',
            ARRAY['fields', 'customFields', fresh], item_values #> '{fields,customFields,estimate}')
        WHERE workspace_id = field.workspace_id AND (item_values #> '{fields,customFields}') ? 'estimate';
        UPDATE work_item_drafts SET item_values = jsonb_set(item_values #- '{fields,customFields,estimate}',
            ARRAY['fields', 'customFields', fresh], item_values #> '{fields,customFields,estimate}')
        WHERE workspace_id = field.workspace_id AND (item_values #> '{fields,customFields}') ? 'estimate';
        UPDATE work_item_displays SET property_order = (
            SELECT jsonb_agg(CASE WHEN entry = '"estimate"' THEN to_jsonb(fresh) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(property_order) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND property_order ? 'estimate';
        -- Only the field of a condition or of an order reads like this. In a text the quotes are
        -- escaped. An edit that somebody has open would bring the former key back too.
        UPDATE saved_views SET definition = replace(definition::text, '"field": "estimate"', '"field": ' || to_jsonb(fresh)::text)::jsonb,
            updated_at = GREATEST(now(), updated_at + interval '1 microsecond')
        WHERE workspace_id = field.workspace_id AND (definition::text LIKE '%"field": "estimate"%' OR definition ->> 'groupBy' = 'estimate'
            OR definition -> 'properties' ? 'estimate' OR definition #> '{options,spreadsheet,columnWidths}' ? 'estimate');
        UPDATE saved_views SET definition = jsonb_set(definition, '{groupBy}', to_jsonb(fresh))
        WHERE workspace_id = field.workspace_id AND definition ->> 'groupBy' = 'estimate';
        UPDATE saved_views SET definition = jsonb_set(definition, '{properties}', (
            SELECT jsonb_agg(CASE WHEN entry = '"estimate"' THEN to_jsonb(fresh) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(definition -> 'properties') WITH ORDINALITY AS listed (entry, place)))
        WHERE workspace_id = field.workspace_id AND definition -> 'properties' ? 'estimate';
        UPDATE saved_views SET definition = jsonb_set(definition #- '{options,spreadsheet,columnWidths,estimate}',
            ARRAY['options', 'spreadsheet', 'columnWidths', fresh], definition #> '{options,spreadsheet,columnWidths,estimate}')
        WHERE workspace_id = field.workspace_id AND definition #> '{options,spreadsheet,columnWidths}' ? 'estimate';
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
-- The former code would take these for grants and requirements of a custom field.
DELETE FROM role_permissions WHERE permission IN ('work_item.view_field', 'work_item.edit_field') AND target = 'estimate';
UPDATE workflow_transitions SET requirements = (
    SELECT COALESCE(jsonb_agg(entry ORDER BY place), '[]')
    FROM jsonb_array_elements(requirements) WITH ORDINALITY AS listed (entry, place)
    WHERE NOT entry @> '{"kind": "field", "key": "estimate"}')
WHERE requirements @> '[{"kind": "field", "key": "estimate"}]';

DROP TABLE work_item_estimates;
ALTER TABLE projects DROP CONSTRAINT projects_estimation_scale_fkey;
ALTER TABLE projects DROP COLUMN estimation_scale_id;
ALTER TABLE workspaces DROP COLUMN estimation_scales_seeded_at;
DROP TABLE estimation_values;
DROP TABLE estimation_scales;
