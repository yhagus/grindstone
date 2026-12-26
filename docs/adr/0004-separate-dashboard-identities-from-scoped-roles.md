# Separate dashboard identities from scoped roles

A user may manage the installation and also work on projects for independent organizations. The active [dashboard identity](../../GLOSSARY.md) is Administrator or Staff. The provider authenticates the user, and a role assignment determines what the user can do within its scope. [Automation identities](0012-authorize-automations-and-approvals.md) and [service accounts](0013-keep-version-one-independent-of-external-services.md#developer-api) have no dashboard of their own.

## Access boundaries

- Administrator access covers installation management. Reading private content requires membership and the appropriate Staff permissions. Audit any exceptional administrative access.
- A workspace is the tenant boundary. Users may belong to multiple workspaces with independent roles.
- An installation Administrator can create a workspace and designate an eligible Staff member as its first owner. A Staff user needs explicit installation permission to create a workspace. Creating it as Administrator confers no Staff access to its content.
- Each workspace has one designated owner with protected transfer and recovery authority. Transfer ownership before the owner can leave or be removed. Renaming, deleting or assigning a role called Owner leaves that relationship intact. The owner's everyday permissions follow the same rules as other members.
- Use the same `identity_type` values, `administrator` and `staff`, for `user_identities` and `user_roles`. Keep the provider separate. A sign-in can activate only the identities [available through that provider](0003-share-one-frontend-and-sign-in.md).
- Use `user_roles` for assignments at installation, workspace, project and folder scope. Evaluate the [configured permissions](0006-configurable-roles-and-workflow-transitions.md) for the active identity and the requested resource. Project management rights confer no installation privileges.
- Changing the role for one folder must preserve assignments in other folders, projects and workspaces.

## Inheritance and sharing

For a Staff action, start at the resource's containing folder, or at its project for a root list. Walk up through parent folders, the project and the workspace. The nearest scope with explicit role assignments for the user supplies the entire set of roles for that resource. A restricted folder stops the search after its own assignments have been checked. Without an applicable grant, deny the action.

Combine grants at the selected scope. A permission left unchecked in one role does not cancel a matching grant in another. Keep each grant's [conditions](0006-configurable-roles-and-workflow-transitions.md#permissions-and-conditions) attached to that grant. A more specific assignment replaces inherited roles even if it grants fewer actions.

For example, a workspace Member may edit work item titles. If their only Velodiva role is Developer and it permits only reading and a particular transition, they lose title editing inside Velodiva. Adding QA in Velodiva gives them the combined Developer and QA permissions there. Their other projects keep their own access rules.

A client can receive workspace membership with a Guest preset and a direct grant to the Documentation folder. The client sees the shared content and only the ancestor information needed to reach it. Sibling folders and other project content remain private. The same visibility rules apply to aggregated work item lists and search.

Pages also support [page-specific visibility and actions](0010-organize-and-share-collaborative-pages.md#visibility-and-actions). A folder grant alone cannot reveal an owner's private page. Apply the effective access rules to live updates, links, Inbox previews and notification delivery.

## Public sharing

Anonymous sharing is off by default for pages, project boards, shared views and [intake forms](0015-triage-requests-before-creating-work-items.md). An installation Administrator must first enable public sharing. An authorized workspace user must then explicitly publish each resource. Enabling the installation setting alone publishes nothing.

Sharing a [reporting dashboard](0014-evaluate-reports-with-viewer-permissions.md) within a workspace grants no additional access to its source data.

## Delegation

People managing roles can delegate only permissions they hold within the relevant scope and conditions. Apply this rule to role creation, edits, assignments and invitations. A person limited to changing their own assigned items cannot grant someone permission to change every item.

## Central authorization

Keep the Protobuf operation policy as the entry check. A shared Go authorization component evaluates the active identity, operation, membership, resource scope, applicable role grants and field conditions. The use case also enforces [workflow requirements](0007-reuse-workflows-and-configure-status-categories.md#transition-requirements) before changing state.

For example, a Developer allowed to move assigned items from Pending to Ready to Test needs a check against the actual item, its current status and its assignees. Apply the same rules to the API, queue jobs, automations, exports and realtime connections using the actor appropriate to each action. Restrict queries before counting or returning rows.

## Consequences for the existing service

The [original user-role key](../../migrations/00002_users.sql#L12-L17) permits only one assignment of a given role per user. The [profile loader and replacement operation](../../internal/data/user.go#L31-L85) combine permissions and replace assignments across the entire account. Both behaviors must change before the service can enforce scoped roles. The [current API permission check](../../internal/server/access.go#L29-L51) also needs a resource-level decision for scoped operations.
