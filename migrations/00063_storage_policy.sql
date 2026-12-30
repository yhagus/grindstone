-- +goose Up
-- A null policy continues to use the installation's deployment defaults.
ALTER TABLE installation_settings
    ADD COLUMN max_file_bytes bigint,
    ADD COLUMN workspace_quota_bytes bigint,
    ADD COLUMN allowed_types text[],
    ADD CONSTRAINT valid_storage_policy CHECK (
        num_nonnulls(max_file_bytes, workspace_quota_bytes, allowed_types) = 0 OR
        (num_nonnulls(max_file_bytes, workspace_quota_bytes, allowed_types) = 3
         AND max_file_bytes BETWEEN 1 AND 5242880000
         AND workspace_quota_bytes BETWEEN 1 AND 1048576000000000
         AND cardinality(allowed_types) BETWEEN 1 AND 256)
    );

-- Only a mismatched confirmation is known to have failed. Older, expired
-- reservations have no recorded reason and remain in the abandoned total.
ALTER TABLE stored_files ADD COLUMN transfer_failed boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE stored_files DROP COLUMN transfer_failed;
ALTER TABLE installation_settings
    DROP COLUMN max_file_bytes,
    DROP COLUMN workspace_quota_bytes,
    DROP COLUMN allowed_types;
