# Separate dashboard identities from scoped roles

A user may manage the installation and also work on projects for independent organizations. The active [dashboard identity](../../GLOSSARY.md) is Administrator or Staff. The provider authenticates the user, and a role assignment determines what the user can do within its scope. [Automation identities](0012-authorize-automations-and-approvals.md) and [service accounts](0013-keep-version-one-independent-of-external-services.md#developer-api) have no dashboard of their own.

## Access boundaries

- Administrator access covers installation management. Reading private content requires membership and the appropriate Staff permissions. Audit any exceptional administrative access.
- A workspace is the tenant boundary. Users may belong to multiple workspaces with independent roles.
- An installation Administrator can create a workspace and designate an eligible Staff member as its first owner. A Staff user needs explicit installation permission to create a workspace. Creating it as Administrator confers no Staff access to its content.
- Each workspace has one designated owner with protected transfer and recovery authority. Transfer ownership before the owner can leave or be removed. Renaming, deleting or assigning a role called Owner leaves that relationship intact. The owner's everyday permissions follow the same rules as other members.
- Recovery means that the owner can always manage the workspace's roles and assign any of them in the scope of the whole workspace. The limit on [delegation](#delegation) does not apply to the grants the owner puts into a role, or to what people gain where their assignment in the scope of the whole workspace decides after the change. Where an assignment in a project or folder decides, before or after the change, the owner is limited like everybody else. Otherwise the owner could open a restricted folder by editing a role that somebody holds there, or that they hold there themselves. Recovery gives no access to content and no authority to assign roles in a project or folder.
- A transfer gives the successor the workspace's Owner preset, if it still exists. The former owner loses that preset in the scope of the whole workspace and receives the Member preset, if it exists. All their other roles stay.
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

Both gates count for each request, read from the database. Disabling the setting closes every link and withdraws nothing, so enabling it again opens those that are left. The Administrator sees how many there are. A withdrawal is always possible and ends a link for good.

A publication covers one resource and nothing around it. Whoever follows a link gets the same refusal for everything that they cannot open, whatever the reason. The server keeps the token of a link readable, because the people who published something have to find its link again. It opens nothing that is not in the same database.

Readers of a published board or view are somebody without a membership whose only grants are to view its place and its public columns. The rights of the publisher count when they publish and never afterwards. A private project or restricted folder below the place therefore stays closed. Readers see no people, no keys and nothing that leads to another resource, and a view may only find, order and group work items by what it shows them. An edit of somebody who may not publish closes the link, so it never shows more.

A published intake form is the only thing that takes something from people without an account. They get a receipt and no way back to their request, its files or the queue, and a secret of the request lets them add files until they submit it. Both gates are locked while a request is stored, so none arrives after a withdrawal. An edit of the form by somebody who may not publish it closes the link here too, because it would otherwise put words in the mouth of the publisher. So does a change of the options, limits or currency of a custom field for which the form asks.

Sharing a [reporting dashboard](0014-evaluate-reports-with-viewer-permissions.md) within a workspace grants no additional access to its source data.

## Delegation

People managing roles can delegate only permissions they hold within the relevant scope and conditions. Apply this rule to role creation, edits, assignments and invitations. A person limited to changing their own assigned items cannot grant someone permission to change every item.

A change may give nobody, in any scope, a grant they did not have there unless the person making it holds that grant in the same scope. The owner is exempt only as far as [recovery](#access-boundaries) goes. The limit covers everyone who holds or inherits a changed role. It also covers removing an assignment, because the member may inherit more without it. A change that exceeds the limit is refused as a whole.

Opening a private project or restricted folder lets people inherit there again and has the same limit. Only grants that mean something in the scope concerned count for it. An Admin can therefore open a project they closed, although the owner may also manage roles, which nobody can do inside a project. Roles, assignments and invitations count every grant.

An open invitation counts as a person who holds the roles it names. Their grants are checked when it is issued and whenever one of the roles changes, and the roles cannot be deleted. Accepting it therefore needs no further check, even when the issuer has lost their rights. It confers those roles on a new member only.

## Central authorization

Keep the Protobuf operation policy as the entry check. A shared Go authorization component evaluates the active identity, operation, membership, resource scope, applicable role grants and field conditions. The use case also enforces [workflow requirements](0007-reuse-workflows-and-configure-status-categories.md#transition-requirements) before changing state.

For example, a Developer allowed to move assigned items from Pending to Ready to Test needs a check against the actual item, its current status and its assignees. Apply the same rules to the API, queue jobs, automations, exports and realtime connections using the actor appropriate to each action. Restrict queries before counting or returning rows.

## Consequences for the existing service

Roles of the installation and of workspaces share the tables `roles`, `role_permissions` and `user_roles`, where a missing workspace marks those of the installation. Every query on them has to say which kind it means. The [API permission check](../../internal/server/access.go) covers the installation and the active identity. Operations on a workspace add the [scoped decision](../../internal/biz/access.go) themselves. A change made of several parts is allowed only when every part is, judged by the creator and the assignees that the item had before it.

The [preview of effective permissions](../../internal/biz/access_preview.go) asks the same decision, so it cannot disagree with the operations. It lists only actions that can be taken on that kind of resource. A project does not show a grant to invite members, for example, because only the assignment at the whole workspace counts for that. Any member may preview their own permissions. Previewing those of somebody else needs the right to assign roles in the scope of the resource. A preview can also show the result of an assignment before anyone makes it. It takes the same authority as the assignment, so it reveals nothing to people who could not make the change. Previews and assignments treat a project, folder or work item where the caller has no permission as unknown.

[Navigation](../../internal/biz/navigation.go) contains the scopes where a user may view all folders, pages or work items, and the ancestors of these with no more than their ID, kind and place. A scope where the user may view only single items, because they created them or are assigned to them, appears in the same reduced way, and only while it holds such an item.

[Queries on records](../../internal/data/access_query.go) repeat the decision in SQL, so that PostgreSQL leaves out what the user may not view before it filters, sorts, groups, counts and pages. A field that the user may not view on a record counts as having no value there. A filter by it does not find the record, a sort puts the record last in both directions, and a grouping puts it in the group without a value. Rows, counts and the rights behind them come from one snapshot.

A work item that the user may not view answers a change like one that does not exist, unless they may make a part of the change. Somebody who may view the item learns that the change is forbidden. A change locks the user and then the workspace before it decides, so a revocation takes effect wholly before or after it. Background work decides in the same way for the user who asked for it, when it runs. No decision is cached.
