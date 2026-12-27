# Configure roles and permissions for individual workflow transitions

Teams decide who can create work items, edit their contents and change their status. A [role](../../GLOSSARY.md) is an editable collection of permissions assigned within a [scope](0004-separate-dashboard-identities-from-scoped-roles.md). Authorization uses those permissions and the current workflow, so a role's name carries no special authority.

## Role presets

Each workspace maintains its own role catalog. Teams can reuse a role in multiple projects and folders, duplicate it or create a new role such as Project Manager, Developer or QA. Role changes stay within the workspace.

Owner, Admin, Member and Guest are starting presets. An explicit seed command fits [Grindstone's deployment model](0002-run-three-application-containers.md). Existing customizations must survive subsequent starts and seed runs.

The folder presets start with the following permissions. Changing a preset or a role name must never grant installation access or transfer workspace ownership.

| Folder action | Admin | Member | Guest |
| --- | --- | --- | --- |
| View contents and comment | Yes | Yes | Yes |
| Create and edit work items | Yes | Yes | No |
| Create pages and subfolders | Yes | Yes | No |
| Manage access and delete the folder | Yes | No | No |

Creating a workspace adds the presets. The [seed command](../../cmd/seed/main.go) adds them once to workspaces that never received them and then leaves those alone. The [installation seeder](../../internal/biz/seed.go) restores only the [catalog of the installation](../../internal/biz/role.go) to the system `admin` role, which is separate from the [catalog of workspaces](../../internal/biz/workspace_permission.go).

## Permissions and conditions

Grant actions separately, including individual work item fields, transitions, relationships and sub-items. For actions on work items, the initial conditions are **All accessible items**, **Created by me** and **Assigned to me**. Each grant applies only within its effective scope. A user with both conditional grants for one action may perform it when either condition matches.

The role editor groups permissions by workspace, project, folder, list, work item, cycle, module, page, comment, attachment, analytics, membership, workflow, integration and settings. Include search, selection of an entire group, role duplication and an effective permissions preview for a user and resource. The same [delegation rules](0004-separate-dashboard-identities-from-scoped-roles.md#delegation) apply to individual and bulk selections.

## Status changes

Each [workflow](0007-reuse-workflows-and-configure-status-categories.md) defines directed transitions. A transition permission identifies both the source and destination status. A role can grant a transition without granting general editing rights. The same rule applies through the work item form, board, bulk operations and API.

The visual workflow designer and the role permission matrix edit the same transition grants. New transitions start with no ordinary role grants. Renaming a status preserves its transitions and their permissions. Deleting a transition removes its grants from every role, so drawing it again starts without any. A role can receive a grant only for a transition that exists.

The role holds the grant, as any other. The matrix stores nothing of its own, and changing it is subject to the same delegation rules as editing the role, also for several roles at once. Managing workflows does not include granting their transitions. Meeting every [requirement](0007-reuse-workflows-and-configure-status-categories.md#transition-requirements) of a transition does not replace its grant.

Consider a Developer with read access and only the **Pending → Ready to Test** transition in Velodiva.

| Request | Result |
| --- | --- |
| Move a Pending work item to Ready to Test | Allow |
| Move it from Ready to Test back to Pending | Deny |
| Move it from Pending directly to Done | Deny |
| Change its title or create a new work item | Deny |
| Change the title as part of an otherwise permitted transition | Deny the entire change |

These results follow from the example grants. A Project Manager can receive all project actions and transitions in Velodiva while holding different permissions in another project. A team can change either role without renaming it.
