# Share PostgreSQL and enforce workspace boundaries

Use one PostgreSQL database and schema for all workspaces. Include `workspace_id` on tenant-owned records and enforce matching workspace references with [composite foreign keys](https://www.postgresql.org/docs/18/ddl-constraints.html). This keeps operations and reporting in one database while preventing a record from referring to a parent in another workspace.

## Identity and access

Use UUIDv7 primary keys for business entities, following the existing [user](../../internal/biz/user.go#L48-L59) and [role](../../internal/biz/role.go#L58-L68) conventions. Keep display names, slugs, project identifiers and work item keys independently editable. Retain permanent aliases where links must survive a change, including [cross-project moves](0008-configure-work-items-and-preserve-activity.md#moves-between-projects).

For example, a work item's workspace and list must match a list in that workspace. The [authorization component](0004-separate-dashboard-identities-from-scoped-roles.md#central-authorization) separately checks whether the caller may read or change the item.

## Fields and search

Use typed columns for standard properties. Store [custom field definitions and typed values](0008-configure-work-items-and-preserve-activity.md#custom-fields) in related tables and use JSONB for flexible field configuration. Adding a custom field should require no schema migration. Typed values support sorting, filtering and aggregation.

Use PostgreSQL full-text search and [text search indexes](https://www.postgresql.org/docs/18/textsearch-indexes.html) in version 1. Match work item keys exactly. Apply [viewer permissions](0014-evaluate-reports-with-viewer-permissions.md#access-to-results) to results, counts and snippets. This keeps the base deployment free of a separate search service.

## Concurrent changes

Use optimistic concurrency control for structured records. If two users edit the same priority from the same revision, surface the stale edit as a conflict and preserve the first saved change. [Collaborative page content](0010-organize-and-share-collaborative-pages.md#editing-and-recovery) uses document synchronization.

## Verification

Align PostgreSQL development and test environments on the [version 18 target](0002-run-three-application-containers.md#deployment-boundary). The current [development configuration](../../compose.yaml#L129) and [test setup](../../tests/support/database.go#L29-L38) still select PostgreSQL 16.

Each change in behavior needs a feature test through a public entry point with literal expectations. Cover complex business rules, PostgreSQL integration, API contracts, scoped permissions, cross-workspace isolation and migrations. Exercise user-facing workflows in the browser and check both English and Bahasa Indonesia.
