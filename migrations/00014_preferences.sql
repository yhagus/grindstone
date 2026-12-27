-- +goose Up
-- How a user likes the application to look and to write dates. A user without a
-- row has the defaults of the application.
CREATE TABLE user_preferences (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    theme text NOT NULL,
    accent text NOT NULL,
    density text NOT NULL,
    font_size text NOT NULL,
    motion text NOT NULL,
    sidebar_appearance text NOT NULL,
    language text NOT NULL, -- empty while the device decides
    time_zone text NOT NULL, -- empty while the device decides
    date_format text NOT NULL,
    time_format text NOT NULL,
    first_weekday text NOT NULL,
    single_key_shortcuts boolean NOT NULL
);

-- How a member arranged the sidebar of one workspace, gone with the membership.
-- favorites lists objects with a type and an id, and the other lists hold text.
CREATE TABLE workspace_navigations (
    workspace_id uuid NOT NULL,
    user_id uuid NOT NULL,
    sidebar_width integer NOT NULL,
    collapsed boolean NOT NULL,
    collapsed_groups jsonb NOT NULL,
    hidden_sections jsonb NOT NULL,
    section_order jsonb NOT NULL,
    favorites jsonb NOT NULL,
    PRIMARY KEY (workspace_id, user_id),
    FOREIGN KEY (workspace_id, user_id) REFERENCES workspace_memberships (workspace_id, user_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE workspace_navigations;
DROP TABLE user_preferences;
