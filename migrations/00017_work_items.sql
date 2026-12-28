-- +goose Up
-- What kinds of work the items of a workspace can be. position orders them.
CREATE TABLE work_item_types (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    icon text NOT NULL DEFAULT '',
    color text NOT NULL,
    description text NOT NULL DEFAULT '',
    position integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT work_item_types_name_key UNIQUE (workspace_id, name)
);

-- How urgent the items of a workspace can be. position is the rank, and the lowest
-- is the most urgent.
CREATE TABLE work_item_priorities (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    icon text NOT NULL DEFAULT '',
    color text NOT NULL,
    position integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT work_item_priorities_name_key UNIQUE (workspace_id, name)
);

-- NULL until the workspace received its types, priorities and kinds of relationships, from the seed when the
-- workspace is older than they are.
ALTER TABLE workspaces ADD COLUMN work_item_catalogs_seeded_at timestamptz;

-- A project offers every type, also later ones, unless restricts_types is set. Then it
-- offers those in project_work_item_types, at least one.
ALTER TABLE projects ADD COLUMN restricts_types boolean NOT NULL DEFAULT false;
CREATE TABLE project_work_item_types (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    type_id uuid NOT NULL,
    PRIMARY KEY (workspace_id, project_id, type_id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, type_id) REFERENCES work_item_types (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX project_work_item_types_type_idx ON project_work_item_types (workspace_id, type_id);

CREATE TABLE project_labels (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    color text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, project_id, id),
    CONSTRAINT project_labels_name_key UNIQUE (project_id, name),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);

-- What the work items of a workspace can have besides their standard fields. key names
-- the field in grants, requirements and values, and config holds what the type leaves
-- open, so another field needs no migration.
CREATE TABLE custom_fields (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    key text NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    type text NOT NULL,
    config jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT custom_fields_key_key UNIQUE (workspace_id, key)
);

-- What a project, or a list when list_id is not NULL, decides about a custom field. For
-- its field the entry of a list wins over that of its project. default_value is the JSON
-- of a value, or NULL for none.
CREATE TABLE field_activations (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    field_id uuid NOT NULL,
    project_id uuid NOT NULL,
    list_id uuid,
    is_enabled boolean NOT NULL,
    is_required boolean NOT NULL,
    default_value jsonb,
    position integer NOT NULL,
    CONSTRAINT field_activations_place_key UNIQUE NULLS NOT DISTINCT (project_id, list_id, field_id),
    FOREIGN KEY (workspace_id, field_id) REFERENCES custom_fields (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, list_id) REFERENCES project_nodes (project_id, id) ON DELETE CASCADE
);
CREATE INDEX field_activations_field_idx ON field_activations (workspace_id, field_id);

-- The key of a work item is the identifier of its project with a number that is given
-- once, here the next one.
ALTER TABLE projects ADD COLUMN next_item_number integer NOT NULL DEFAULT 1;
-- For the references of work items, which name no workflow.
ALTER TABLE workflow_statuses ADD CONSTRAINT workflow_statuses_id_key UNIQUE (workspace_id, id);

-- A deletion can take a work item with its sub-items.
ALTER TABLE deletions DROP CONSTRAINT deletions_resource_kind_check;
ALTER TABLE deletions ADD CONSTRAINT deletions_resource_kind_check CHECK (resource_kind IN ('project', 'folder', 'list', 'work_item'));

-- The status is one of the effective workflow of the list. deletion_id marks what went to
-- the Trash, with its list or with a work item above it or itself. parent_id leads to a work item of
-- any list of the project and never in a circle, which the application checks.
CREATE TABLE work_items (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    list_id uuid NOT NULL,
    status_id uuid NOT NULL,
    type_id uuid NOT NULL,
    priority_id uuid,
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    start_date date,
    due_date date,
    review_link text NOT NULL DEFAULT '',
    parent_id uuid,
    created_by uuid REFERENCES users(id) ON DELETE SET NULL,
    archived_at timestamptz,
    deletion_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    UNIQUE (workspace_id, project_id, id),
    CONSTRAINT work_items_dates_check CHECK (due_date >= start_date),
    CONSTRAINT work_items_parent_check CHECK (parent_id <> id),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (project_id, list_id) REFERENCES project_nodes (project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, parent_id) REFERENCES work_items (workspace_id, project_id, id) ON DELETE SET NULL (parent_id),
    FOREIGN KEY (workspace_id, status_id) REFERENCES workflow_statuses (workspace_id, id),
    FOREIGN KEY (workspace_id, type_id) REFERENCES work_item_types (workspace_id, id),
    FOREIGN KEY (workspace_id, priority_id) REFERENCES work_item_priorities (workspace_id, id),
    FOREIGN KEY (workspace_id, deletion_id) REFERENCES deletions (workspace_id, id)
);
CREATE INDEX work_items_list_idx ON work_items (project_id, list_id, status_id);
CREATE INDEX work_items_status_idx ON work_items (workspace_id, status_id);
CREATE INDEX work_items_type_idx ON work_items (workspace_id, type_id);
CREATE INDEX work_items_priority_idx ON work_items (workspace_id, priority_id);
CREATE INDEX work_items_created_by_idx ON work_items (created_by);
CREATE INDEX work_items_parent_idx ON work_items (workspace_id, project_id, parent_id) WHERE parent_id IS NOT NULL;
CREATE INDEX work_items_deletion_idx ON work_items (deletion_id);

-- An assignment ends with the membership, not with the access to the work item.
CREATE TABLE work_item_assignees (
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    user_id uuid NOT NULL,
    is_primary boolean NOT NULL,
    PRIMARY KEY (item_id, user_id),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX work_item_assignees_primary_idx ON work_item_assignees (item_id) WHERE is_primary;
CREATE INDEX work_item_assignees_user_idx ON work_item_assignees (workspace_id, user_id);

CREATE TABLE work_item_labels (
    workspace_id uuid NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    label_id uuid NOT NULL,
    PRIMARY KEY (item_id, label_id),
    FOREIGN KEY (workspace_id, project_id, item_id) REFERENCES work_items (workspace_id, project_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, project_id, label_id) REFERENCES project_labels (workspace_id, project_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_labels_label_idx ON work_item_labels (workspace_id, project_id, label_id);

-- Every key that was ever given. It outlives its work item and its project, so that nobody
-- gets it again. That is why project_id refers to nothing.
CREATE TABLE work_item_keys (
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    project_id uuid NOT NULL,
    number integer NOT NULL,
    item_id uuid,
    is_current boolean NOT NULL,
    PRIMARY KEY (project_id, number),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE SET NULL (item_id)
);
CREATE UNIQUE INDEX work_item_keys_current_idx ON work_item_keys (item_id) WHERE is_current;
CREATE INDEX work_item_keys_item_idx ON work_item_keys (workspace_id, item_id);
-- The identifiers of a purged project that gave a key stay too.
ALTER TABLE project_identifiers DROP CONSTRAINT project_identifiers_workspace_id_project_id_fkey;
ALTER TABLE project_identifiers ADD CONSTRAINT project_identifiers_workspace_id_fkey
    FOREIGN KEY (workspace_id) REFERENCES workspaces(id) ON DELETE CASCADE;

-- The history of the work items. changes lists {field, fieldId, before, after} with the names
-- of that time. fields decides who may read them: it has the ID of a custom field, whose key
-- another one can get later, and the key of any other field.
CREATE TABLE work_item_activities (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    kind text NOT NULL,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    at timestamptz NOT NULL,
    fields text[] NOT NULL,
    changes jsonb NOT NULL,
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_activities_item_idx ON work_item_activities (workspace_id, item_id, at DESC, id DESC);
CREATE INDEX work_item_activities_actor_idx ON work_item_activities (actor_id);

-- What a work item has in a custom field: one row, or one for each option, user or work item
-- of a list. The type of the field says which column has the value.
CREATE TABLE work_item_field_values (
    workspace_id uuid NOT NULL,
    item_id uuid NOT NULL,
    field_id uuid NOT NULL,
    text_value text,
    number_value numeric,
    date_value date,
    time_value timestamptz,
    boolean_value boolean,
    option_id uuid,
    user_id uuid,
    other_item_id uuid,
    CONSTRAINT work_item_field_values_key UNIQUE NULLS NOT DISTINCT (item_id, field_id, option_id, user_id, other_item_id),
    CONSTRAINT work_item_field_values_one_check CHECK (
        num_nonnulls(text_value, number_value, date_value, time_value, boolean_value, option_id, user_id, other_item_id) = 1),
    FOREIGN KEY (workspace_id, item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, field_id) REFERENCES custom_fields (workspace_id, id),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, other_item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
-- For comparisons within a field. A long text is too large for an index, so compare its
-- start first.
CREATE INDEX work_item_field_values_field_idx ON work_item_field_values (workspace_id, field_id);
CREATE INDEX work_item_field_values_text_idx ON work_item_field_values (field_id, left(text_value, 100)) WHERE text_value IS NOT NULL;
CREATE INDEX work_item_field_values_number_idx ON work_item_field_values (field_id, number_value) WHERE number_value IS NOT NULL;
CREATE INDEX work_item_field_values_date_idx ON work_item_field_values (field_id, date_value) WHERE date_value IS NOT NULL;
CREATE INDEX work_item_field_values_time_idx ON work_item_field_values (field_id, time_value) WHERE time_value IS NOT NULL;
CREATE INDEX work_item_field_values_boolean_idx ON work_item_field_values (field_id, boolean_value) WHERE boolean_value IS NOT NULL;
CREATE INDEX work_item_field_values_option_idx ON work_item_field_values (field_id, option_id) WHERE option_id IS NOT NULL;
CREATE INDEX work_item_field_values_user_idx ON work_item_field_values (workspace_id, user_id, field_id) WHERE user_id IS NOT NULL;
CREATE INDEX work_item_field_values_other_item_idx ON work_item_field_values (workspace_id, other_item_id, field_id) WHERE other_item_id IS NOT NULL;

-- How a member likes to see the work items of one workspace, gone with the membership. The
-- lists hold text.
CREATE TABLE work_item_displays (
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    presentation text NOT NULL,
    property_order jsonb NOT NULL,
    collapsed_sections jsonb NOT NULL,
    PRIMARY KEY (workspace_id, user_id),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);

-- What links between work items can mean. outward_key and inward_key name the two readings
-- in requirements of transitions. One that is not directional has no inverse_name and no
-- inward_key.
CREATE TABLE relationship_kinds (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name text NOT NULL,
    inverse_name text NOT NULL,
    is_directional boolean NOT NULL,
    outward_key text NOT NULL,
    inward_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (workspace_id, id),
    CONSTRAINT relationship_kinds_key_key UNIQUE (workspace_id, outward_key)
);

-- A link reads as the name of its kind at from_item_id. For a kind that is not directional
-- the lower ID comes first, so that the same link cannot be there in reverse.
CREATE TABLE work_item_links (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    kind_id uuid NOT NULL,
    from_item_id uuid NOT NULL,
    to_item_id uuid NOT NULL,
    CONSTRAINT work_item_links_key UNIQUE (from_item_id, to_item_id, kind_id),
    CONSTRAINT work_item_links_ends_check CHECK (from_item_id <> to_item_id),
    FOREIGN KEY (workspace_id, kind_id) REFERENCES relationship_kinds (workspace_id, id),
    FOREIGN KEY (workspace_id, from_item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE,
    FOREIGN KEY (workspace_id, to_item_id) REFERENCES work_items (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_links_kind_idx ON work_item_links (workspace_id, kind_id);
CREATE INDEX work_item_links_from_idx ON work_item_links (workspace_id, from_item_id);
CREATE INDEX work_item_links_to_idx ON work_item_links (workspace_id, to_item_id);

-- A work item that a member has not created yet, gone with the membership. Nobody else reads
-- it. It may hold what is not valid now, so item_values are the members of a creation as
-- somebody typed them, and list_id and template_id refer to nothing.
CREATE TABLE work_item_drafts (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    list_id uuid,
    template_id uuid,
    item_values jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);
CREATE INDEX work_item_drafts_user_idx ON work_item_drafts (workspace_id, user_id, updated_at DESC);

-- What new work items can start with in every list of the workspace, or of the project when
-- project_id is not NULL. What item_values name can be gone since they were stored.
CREATE TABLE work_item_templates (
    id uuid PRIMARY KEY,
    workspace_id uuid NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    project_id uuid,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    item_values jsonb NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE
);
CREATE INDEX work_item_templates_project_idx ON work_item_templates (workspace_id, project_id);

-- A preset that lost workspace.update was customized and stays as it is.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, added.permission
FROM roles
CROSS JOIN (VALUES ('work_item.configure'), ('field.manage'), ('work_item.archive'), ('work_item.delete')) AS added (permission)
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'workspace.update'
WHERE roles.workspace_id IS NOT NULL AND roles.preset IN ('owner', 'admin')
ON CONFLICT DO NOTHING;
-- Neither does one that lost the right to create work.
INSERT INTO role_permissions (role_id, permission)
SELECT roles.id, 'work_item.archive'
FROM roles
JOIN role_permissions AS held ON held.role_id = roles.id AND held.permission = 'work_item.create'
WHERE roles.workspace_id IS NOT NULL AND roles.preset = 'member'
ON CONFLICT DO NOTHING;

-- +goose Down
-- The former code does not know them, in whatever role they are.
DELETE FROM role_permissions WHERE permission IN ('work_item.configure', 'field.manage', 'work_item.archive', 'work_item.delete');

DROP TABLE work_item_templates;
DROP TABLE work_item_drafts;
DROP TABLE work_item_links;
DROP TABLE relationship_kinds;
DROP TABLE work_item_displays;
DROP TABLE work_item_field_values;
DROP TABLE work_item_activities;
-- The former code knows the identifiers of existing projects alone.
DELETE FROM project_identifiers WHERE project_id NOT IN (SELECT id FROM projects);
ALTER TABLE project_identifiers DROP CONSTRAINT project_identifiers_workspace_id_fkey;
ALTER TABLE project_identifiers ADD CONSTRAINT project_identifiers_workspace_id_project_id_fkey
    FOREIGN KEY (workspace_id, project_id) REFERENCES projects (workspace_id, id) ON DELETE CASCADE;
DROP TABLE work_item_keys;
DROP TABLE work_item_labels;
DROP TABLE work_item_assignees;
DROP TABLE work_items;
-- What they took is gone with the work items.
DELETE FROM deletions WHERE resource_kind = 'work_item';
ALTER TABLE deletions DROP CONSTRAINT deletions_resource_kind_check;
ALTER TABLE deletions ADD CONSTRAINT deletions_resource_kind_check CHECK (resource_kind IN ('project', 'folder', 'list'));
ALTER TABLE workflow_statuses DROP CONSTRAINT workflow_statuses_id_key;
ALTER TABLE projects DROP COLUMN next_item_number;
DROP TABLE field_activations;
DROP TABLE custom_fields;
DROP TABLE project_labels;
DROP TABLE project_work_item_types;
ALTER TABLE projects DROP COLUMN restricts_types;
ALTER TABLE workspaces DROP COLUMN work_item_catalogs_seeded_at;
DROP TABLE work_item_priorities;
DROP TABLE work_item_types;
