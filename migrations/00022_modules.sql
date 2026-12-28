-- +goose Up
-- The deliverables by which a project groups its work. The lead is a member of the workspace,
-- and the end of the membership clears it. archived_at is NULL while people work on a module.
CREATE TABLE modules (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    lead_id uuid,
    status text NOT NULL DEFAULT 'BACKLOG' CHECK (status IN ('BACKLOG', 'PLANNED', 'IN_PROGRESS', 'PAUSED', 'COMPLETED', 'CANCELLED')),
    start_date date,
    due_date date,
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    UNIQUE (workspace_id, project_id, id),
    CONSTRAINT modules_dates_check CHECK (due_date >= start_date),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, lead_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE SET NULL (lead_id)
);
CREATE INDEX modules_lead_idx ON modules (workspace_id, lead_id);

CREATE TABLE module_members (
    workspace_id uuid NOT NULL,
    module_id uuid NOT NULL,
    user_id uuid NOT NULL,
    PRIMARY KEY (module_id, user_id),
    FOREIGN KEY (workspace_id, module_id) REFERENCES modules (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX module_members_user_idx ON module_members (workspace_id, user_id);

-- The links of a module in their order.
CREATE TABLE module_links (
    workspace_id uuid NOT NULL,
    module_id uuid NOT NULL,
    position integer NOT NULL,
    title text NOT NULL,
    url text NOT NULL,
    PRIMARY KEY (module_id, position),
    FOREIGN KEY (workspace_id, module_id) REFERENCES modules (workspace_id, id) ON DELETE CASCADE
);

-- Which work items a module has, also while it is archived. Both are of the same project.
CREATE TABLE module_items (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    module_id uuid NOT NULL,
    item_id uuid NOT NULL,
    PRIMARY KEY (item_id, module_id),
    FOREIGN KEY (workspace_id, project_id, module_id) REFERENCES modules (workspace_id, project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, item_id) REFERENCES work_items (workspace_id, project_id, id) ON DELETE CASCADE
);
CREATE INDEX module_items_module_idx ON module_items (workspace_id, project_id, module_id);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'module.manage'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;

-- Every work item has a field with the key modules from now on. A custom field that has the
-- key already gets another one, with everything that names it, or its grants, requirements
-- and saved values would be about the new field.
-- +goose StatementBegin
DO $$
DECLARE
    field record;
    fresh text;
    attempt integer;
BEGIN
    FOR field IN SELECT id, workspace_id FROM custom_fields WHERE key = 'modules' LOOP
        fresh := 'modules_field';
        attempt := 1;
        WHILE EXISTS (SELECT FROM custom_fields WHERE workspace_id = field.workspace_id AND key = fresh)
            OR EXISTS (SELECT FROM role_permissions JOIN roles ON roles.id = role_permissions.role_id
                WHERE roles.workspace_id = field.workspace_id AND role_permissions.target = fresh) LOOP
            attempt := attempt + 1;
            fresh := 'modules_field_' || attempt;
        END LOOP;

        UPDATE custom_fields SET key = fresh, updated_at = GREATEST(now(), updated_at + interval '1 microsecond') WHERE id = field.id;
        -- A form of the role that somebody has open would bring the former key back.
        UPDATE roles SET updated_at = GREATEST(now(), updated_at + interval '1 microsecond')
        WHERE workspace_id = field.workspace_id AND EXISTS (SELECT FROM role_permissions
            WHERE role_id = roles.id AND permission IN ('work_item.view_field', 'work_item.edit_field') AND target = 'modules');
        UPDATE role_permissions SET target = fresh FROM roles
        WHERE roles.id = role_permissions.role_id AND roles.workspace_id = field.workspace_id
            AND role_permissions.permission IN ('work_item.view_field', 'work_item.edit_field') AND role_permissions.target = 'modules';
        UPDATE workflow_transitions SET requirements = (
            SELECT jsonb_agg(CASE WHEN entry ->> 'kind' = 'custom_field' AND entry ->> 'key' = 'modules'
                THEN jsonb_set(entry, '{key}', to_jsonb(fresh)) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(requirements) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND requirements @> '[{"kind": "custom_field", "key": "modules"}]';
        UPDATE work_item_templates SET item_values = jsonb_set(item_values #- '{fields,customFields,modules}',
            ARRAY['fields', 'customFields', fresh], item_values #> '{fields,customFields,modules}')
        WHERE workspace_id = field.workspace_id AND (item_values #> '{fields,customFields}') ? 'modules';
        UPDATE work_item_drafts SET item_values = jsonb_set(item_values #- '{fields,customFields,modules}',
            ARRAY['fields', 'customFields', fresh], item_values #> '{fields,customFields,modules}')
        WHERE workspace_id = field.workspace_id AND (item_values #> '{fields,customFields}') ? 'modules';
        UPDATE work_item_displays SET property_order = (
            SELECT jsonb_agg(CASE WHEN entry = '"modules"' THEN to_jsonb(fresh) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(property_order) WITH ORDINALITY AS listed (entry, place))
        WHERE workspace_id = field.workspace_id AND property_order ? 'modules';
        -- Only the field of a condition or of an order reads like this. In a text the quotes are
        -- escaped. An edit that somebody has open would bring the former key back too.
        UPDATE saved_views SET definition = replace(definition::text, '"field": "modules"', '"field": ' || to_jsonb(fresh)::text)::jsonb,
            updated_at = GREATEST(now(), updated_at + interval '1 microsecond')
        WHERE workspace_id = field.workspace_id AND (definition::text LIKE '%"field": "modules"%' OR definition ->> 'groupBy' = 'modules'
            OR definition -> 'properties' ? 'modules' OR definition #> '{options,spreadsheet,columnWidths}' ? 'modules');
        UPDATE saved_views SET definition = jsonb_set(definition, '{groupBy}', to_jsonb(fresh))
        WHERE workspace_id = field.workspace_id AND definition ->> 'groupBy' = 'modules';
        UPDATE saved_views SET definition = jsonb_set(definition, '{properties}', (
            SELECT jsonb_agg(CASE WHEN entry = '"modules"' THEN to_jsonb(fresh) ELSE entry END ORDER BY place)
            FROM jsonb_array_elements(definition -> 'properties') WITH ORDINALITY AS listed (entry, place)))
        WHERE workspace_id = field.workspace_id AND definition -> 'properties' ? 'modules';
        UPDATE saved_views SET definition = jsonb_set(definition #- '{options,spreadsheet,columnWidths,modules}',
            ARRAY['options', 'spreadsheet', 'columnWidths', fresh], definition #> '{options,spreadsheet,columnWidths,modules}')
        WHERE workspace_id = field.workspace_id AND definition #> '{options,spreadsheet,columnWidths}' ? 'modules';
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
DELETE FROM role_permissions WHERE permission = 'module.manage'
    OR permission IN ('work_item.view_field', 'work_item.edit_field') AND target = 'modules';

DROP TABLE module_items;
DROP TABLE module_links;
DROP TABLE module_members;
DROP TABLE modules;
