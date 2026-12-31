# Release and recover a self-hosted installation

Version 1 targets a single-server Compose deployment with optional external PostgreSQL, Redis and RustFS. Ship immutable, semantically versioned frontend and backend images. The API and queue/scheduler use the same backend image with separate startup arguments, keeping upgrades and recovery aligned across the [three application containers](0002-run-three-application-containers.md).

## Environments

| Environment | Contract |
| --- | --- |
| Development | Hot reload, shared or local dependencies and mail capture. Preserve settings across repeated setup. |
| Production | Optimized images, configurable persistent storage, service health checks and explicit maintenance commands. |
| Test | Isolated, disposable dependencies and data. Never reuse the operator's live data or credentials. |

Give PostgreSQL, Redis, RustFS and local backup staging explicit, configurable storage locations. Preserve data across container replacement. Keep structured application and job logs available in the base deployment. Make the existing OpenTelemetry, Prometheus, Grafana and Jaeger monitoring profile optional. Provide [basic health and job controls](0003-share-one-frontend-and-sign-in.md#administrative-controls) within the Administrator dashboard.

## Installation and upgrades

The target installation flow is to prepare the root environment from the complete `.env.example`, run `make setup`, then use `make up`, `make deploy-db-migrate`, `make deploy-db-seed` and `make deploy-storage-init`. The prefix keeps them apart from `make db-migrate` and `make db-seed`, which act on development. The [installation guide](../installation.md) explains each step. Setup fills missing secrets, preserves existing settings and validates configuration. A seed run must preserve team customizations. Keep registrations closed until initialization succeeds. The initial Administrator completes setup at the [frontend entry point](0003-share-one-frontend-and-sign-in.md#routing).

Keep deployment secrets outside the application database. Recover essential keys separately, including the shared outbox encryption key. Product settings belong in [administrative controls](0003-share-one-frontend-and-sign-in.md#administrative-controls).

Before an upgrade, check image and schema compatibility and verify a recoverable backup. Migrate explicitly from one process. Verify readiness, sign-in, job delivery and file access after rollout. Document when the previous images can run with the new schema and when restoring the matched backup is required. Never assume a down migration preserves data.

## Backup and restoration

Provide `grindstone backup create`, `list`, `verify` and `restore` as operator commands. Include PostgreSQL, the corresponding RustFS objects, recoverable configuration, schema and application versions and a manifest with integrity checksums. Keep backup encryption keys and the secret recovery procedure separate from backup contents.

Support scheduled encrypted backups and configurable retention. Keep independent copies away from the original host. Test a restore into a clean installation, including reading a retained page version, retrieving an attachment and checking pending jobs. A checksum check alone does not demonstrate recovery.
