# Spec 03 — Establish workspaces, membership and ownership

Review copy of [Grindstone #3](https://github.com/yhagus/grindstone/issues/3). GitHub tracks implementation progress.

## Problem Statement

Two organizations can share an installation and some of the same people. They need separate membership, a reliable way to transfer responsibility and links that continue working after a rename.

## Solution

Let an authorized creator establish a workspace with one accountable Staff owner. Let members accept invitations, switch organizations and leave without losing unrelated access.

## User Stories

1. As an Administrator, I want to create a workspace for eligible Staff, so that a team can start before it has roles.
2. As an authorized Staff user, I want to create a workspace with an installation grant, so that I can start a team without installation administration.
3. As a member, I want creation denied to unprivileged users, so that our installation controls new organizations.
4. As a creator, I want to choose a readable unique address, so that members can recognize the workspace.
5. As a member, I want old links to survive a rename, so that bookmarks still reach the right organization.
6. As a new Staff user, I want a clear empty state, so that I know when I have no memberships.
7. As a membership manager, I want to invite eligible people and review members and pending invitations, so that I can manage participation.
8. As an invitee, I want to accept an invitation under my own account, so that joining another team preserves my other memberships.
9. As a membership manager, I want to withdraw invitations or remove members, so that an old invitation cannot restore access.
10. As a member, I want to switch workspaces and reload a specific address, so that I always know whose information I see.
11. As a former member, I want old screens and links to lose access, so that private information stays with the team.
12. As a Workspace Owner, I want to retain transfer and recovery authority through role changes, so that an editable role cannot orphan the workspace.
13. As a Workspace Owner, I want to transfer to one eligible member and then leave, so that the team retains control.
14. As an auditor, I want to see who transferred ownership, so that competing requests can be reconciled.
15. As a member, I want installation administration kept separate from membership, so that provisioning alone cannot reveal our work.

## Implementation Decisions

- **D1. Workspace records.** Add UUIDv7 workspaces, memberships, invitations and a designated owner in shared PostgreSQL. Use workspace_id and matching composite references on workspace-owned records. Create workspace, owner and membership atomically.
- **D2. Creation.** Authorize the active Administrator or Staff with explicit installation creation permission. Require an eligible Staff owner. Creating as Administrator confers no Staff content grant. Add creation and owner selection in the relevant dashboards.
- **D3. Addresses.** Add /api/v1/workspaces and use stable workspace IDs for shallow scoped APIs. Add slug-based Staff routes such as /atlas and the administration workspace list under /admin/workspaces. Reserve existing application paths including admin and api. Reject conflicts and retain aliases on rename.
- **D4. Membership.** Add protected list, invitation, acceptance, withdrawal, removal and leave operations and screens. Use Spec 02 onboarding for a new account. Bind acceptance to the intended eligible user and workspace, recheck current authority and prevent replay. Roll back incomplete changes.
- **D5. Ownership.** Maintain one accountable member independently of role names and everyday grants. Add a protected owner recovery and transfer action. Reject foreign or stale successors and block removal, departure, loss of Staff eligibility or deactivation before transfer. Audit successful transfer.
- **D6. Isolation.** Check active identity and workspace access on every scoped read and write. Use the installation grant for provisioning. Keep initial membership operations explicitly authorized and apply configurable delegation when Spec 04 arrives. Add a switcher, empty state and reload handling. Clear stale views and cached data on membership or workspace changes. Apply the same eligibility guard to account administration.

## Testing Decisions

Check observable behavior with literal expectations on disposable data. Extend the existing Go feature suites against built commands and the real API. Run the browser journeys in Chromium in English and Bahasa Indonesia. Exercise explicit migrations on clean and upgraded databases for schema changes.

- Extend user and role API tests with two workspaces. Allow Administrator provisioning and explicitly granted Staff creation, reject ordinary Staff and invalid owners. Expect zero partial workspaces on failure. Test conflicting slugs, reserved paths and old links after rename.
- Extend session browser tests with two memberships. Switch, reload, withdraw one membership and retry a stale invitation. Expect one accessible workspace. Check direct IDs, invitations, counts and cached navigation as a nonmember.
- Race transfers from the same owner, reject a foreign successor and verify exactly one owner through the public member list. Exercise deactivation before transfer and departure afterwards. Repeat after an Owner role rename when Spec 04 lands.

## Out of Scope

Reusable role editing and delegation arrive in Spec 04. Project creation, folder sharing and project data belong to Spec 06. Account admission remains in Spec 02.

## Further Notes

Requires Spec 02. Establish ownership and membership checks before exposing workspace data. See ADRs 0003, 0004, 0013 and 0017.

Record the commands, observed results and remaining limitations on this issue before closure.
