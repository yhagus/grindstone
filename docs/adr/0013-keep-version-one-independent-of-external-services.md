# Keep version one independent of external services

Grindstone is internal-first. Version 1 supports internal workflows, a documented developer API and optional generic webhooks. Teams can connect their own tools without adding a provider-specific client or another required application container.

## Release scope

Use local sign-in and Inbox as the self-contained path. Preserve the provider-aware identity model and existing outgoing mail capability. No external sign-in, notification or automation service is required to manage projects.

Keep native Git hosting connectors, incoming email, chat platform integrations, marketplaces, executable plugins and a provider extension framework outside version 1. A team may run a webhook receiver independently. The [Plane migration](0001-build-grindstone-for-teams-moving-from-plane.md) remains a separate future specification.

## Developer API

Expose versioned business operations under `/api/v1` using the existing Protobuf-first Kratos conventions. Generate OpenAPI documentation and use consistent filtering, pagination and error responses. Apply the same [scoped access rules](0004-separate-dashboard-identities-from-scoped-roles.md) and workflow checks as the dashboard.

Use `/api/v1/workspaces` for the workspace collection. Prefix tenant-owned operations with `/api/v1/workspaces/{workspace_id}`. Keep resource paths shallow and filter collections by project, folder or list through query parameters. Moving a folder never requires rewriting descendant API paths.

| Example operation | Path |
| --- | --- |
| List or create projects | `/api/v1/workspaces/{workspace_id}/projects` |
| Read a project | `/api/v1/workspaces/{workspace_id}/projects/{project_id}` |
| Read or update an item | `/api/v1/workspaces/{workspace_id}/work-items/{id}` |

Use cursor pagination for work items, Inbox, activity and comments. Use offset pagination for administration and small configuration tables. Order results deterministically and filter on the server. The frontend virtualizes large lists and board columns.

Personal access tokens act on behalf of their users. Dedicated service accounts receive their own scoped roles. Support restricted permissions, expiration, revocation, last-used timestamps and activity logs for credentials.

## Webhooks

Incoming webhooks can trigger [automation rules](0012-authorize-automations-and-approvals.md#rules). The rule's permissions govern its actions.

For outgoing webhooks, authorized workspace administrators can subscribe an endpoint to selected events and filter by resource. Cover work items, status changes, approvals, comments, projects, cycles, pages, membership, time entries and automation outcomes. Support signed payloads, delivery history, retries, manual redelivery and secret rotation.

For example, a team can subscribe its own receiver to **Ready to Test** changes in Velodiva. Grindstone sends a generic event to that receiver. The receiver decides how to format and post a Discord notification. The team manages bot credentials outside Grindstone.
