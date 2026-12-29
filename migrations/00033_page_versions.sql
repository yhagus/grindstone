-- +goose Up
-- States of pages that people can go back to. They hold the content itself and refer to no update
-- or snapshot, so joining these changes no version.
--
-- superseded_at is when a later version replaced this one as the latest, or when it lost its name
-- after that. The retention of a version without a name counts from there, and the latest version
-- has none. authors are users who wrote since the version before. They have no foreign key: the worker that
-- makes versions must not wait for an account that is being deleted while it holds a page.
CREATE TABLE page_versions (
    id uuid PRIMARY KEY,
    page_id uuid NOT NULL REFERENCES page_documents (page_id) ON DELETE CASCADE,
    revision bigint NOT NULL CHECK (revision >= 0),
    name text NOT NULL DEFAULT '',
    authors uuid[] NOT NULL DEFAULT '{}',
    content jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    superseded_at timestamptz,
    -- Of a restored version: when the version that it repeats was made, and which one that is while it exists.
    restored_from_at timestamptz,
    restored_from uuid REFERENCES page_versions (id) ON DELETE SET NULL,
    CHECK (restored_from IS NULL OR restored_from_at IS NOT NULL),
    -- Two workers cannot make the same version, and it sorts the versions of a page.
    UNIQUE (page_id, revision)
);
CREATE INDEX page_versions_expiring_idx ON page_versions (superseded_at) WHERE name = '' AND superseded_at IS NOT NULL;
CREATE INDEX page_versions_restored_idx ON page_versions (restored_from);

-- Up to which revision the versions of a page go, and since when and by whom there were edits that no version
-- has. unversioned_since is NULL when there are none.
ALTER TABLE page_documents
    ADD COLUMN versioned_revision bigint NOT NULL DEFAULT 0,
    ADD COLUMN unversioned_since timestamptz,
    ADD COLUMN unversioned_by uuid[] NOT NULL DEFAULT '{}';
UPDATE page_documents SET unversioned_since = now() WHERE revision > 0;
CREATE INDEX page_documents_unversioned_idx ON page_documents (unversioned_since) WHERE unversioned_since IS NOT NULL;

ALTER TABLE workspaces ADD COLUMN page_version_retention_days integer NOT NULL DEFAULT 90
    CHECK (page_version_retention_days BETWEEN 1 AND 3650);

-- +goose Down
ALTER TABLE workspaces DROP COLUMN page_version_retention_days;
ALTER TABLE page_documents DROP COLUMN versioned_revision, DROP COLUMN unversioned_since, DROP COLUMN unversioned_by;
DROP TABLE page_versions;
