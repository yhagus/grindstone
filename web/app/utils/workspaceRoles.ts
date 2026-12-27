import type { components } from "../generated/api";
import { rejectedFields } from "./api";

export type WorkspaceRole = components["schemas"]["v1WorkspaceRoleView"];
/** A permission that a role gives, limited by a condition and, for some, to one target. */
export type WorkspaceGrant = components["schemas"]["v1WorkspaceGrant"];
export type WorkspacePermission = WorkspaceGrant["permission"];
export type GrantCondition = WorkspaceGrant["condition"];
/** What the API tells about a permission that roles can give. */
export type CatalogPermission = components["schemas"]["v1WorkspacePermissionView"];

/** What a member may do with a resource, and which roles decide that. */
export type EffectiveAccess = components["schemas"]["v1EffectivePermissionsView"];
/** Where roles are assigned, which is also what a member can have access to. */
export type ScopeKind = EffectiveAccess["resourceKind"];

/** Something in a workspace that members can have access to. */
export interface AccessResource {
  kind: ScopeKind;
  id: string;
  name: string;
}

/** Where somebody assigns roles, with what they may do there themselves. */
export interface AssignmentScope {
  kind: ScopeKind;
  /** The scope of the whole workspace has the ID of the workspace. */
  id: string;
  ownPermissions: readonly WorkspacePermission[];
}

/** A project or folder in which members hold roles. */
export interface MemberScope extends AssignmentScope {
  kind: "project" | "folder";
}

/** The roles that somebody receives in a project or folder. */
export interface ScopeRoles {
  scope: Pick<MemberScope, "kind" | "id">;
  roleIds: string[];
}

/**
 * Each of them lets a member read the roles of the workspace, when they have it there as a whole. To assign
 * roles in a single project or folder is enough too: see `canAssignSomewhere()`.
 */
export const ROLE_READING_PERMISSIONS: readonly WorkspacePermission[] = [
  "workspace.manage_roles",
  "membership.assign_roles",
  "membership.invite",
];

/** The part of the catalog that a permission belongs to: what stands before the dot in its name. */
export type PermissionGroup = WorkspacePermission extends `${infer Group}.${string}`
  ? Group
  : never;

/**
 * The target of a grant for one field whose key nobody has entered yet. An empty target would mean every
 * field. No key can be a space, so the API refuses this one.
 */
export const UNNAMED_FIELD = " ";

const FIELD_KEY = /^[A-Za-z0-9_-]{1,64}$/;

export function isFieldKey(target: string): boolean {
  return FIELD_KEY.test(target);
}

/**
 * Whether selecting the permission is enough to give it to a role. Transitions are added one by one in
 * `<RoleTransitionOption>`.
 */
export function canBeAdded({ available, target }: CatalogPermission): boolean {
  return available && target !== "REQUIRED";
}

/**
 * The grants with which a permission is selected: those that the role has stored, so that taking a
 * removal back restores their limits, or one without limits.
 */
export function startingGrants(
  { name }: CatalogPermission,
  stored: WorkspaceGrant[],
): WorkspaceGrant[] {
  return stored.length > 0 ? stored : [{ permission: name, condition: "ALL", target: "" }];
}

/** Whether both hold the same grants, in any order. */
export function areSameGrants(some: WorkspaceGrant[], others: WorkspaceGrant[]): boolean {
  return withoutGrants(some, others).length === 0 && withoutGrants(others, some).length === 0;
}

/**
 * Repeats on `current` what turned `original` into `edited`. What a role holds of a permission for one
 * target is one choice, and so is taking away the whole permission. An edit of a choice replaces
 * everything that `current` has there. Rebasing each condition by itself would bring back what the user
 * removed, or join two choices to a wider one.
 */
export function repeatGrantEdits(
  original: WorkspaceGrant[],
  edited: WorkspaceGrant[],
  current: WorkspaceGrant[],
): WorkspaceGrant[] {
  const differences = [...withoutGrants(original, edited), ...withoutGrants(edited, original)];
  const isEdited = (grant: WorkspaceGrant): boolean =>
    differences.some((other) => isSameChoice(grant, other)) ||
    isDeselected(grant.permission, original, edited);
  return [...current.filter((grant) => !isEdited(grant)), ...edited.filter(isEdited)];
}

function isSameChoice(one: WorkspaceGrant, other: WorkspaceGrant): boolean {
  return one.permission === other.permission && one.target === other.target;
}

/** Whether the edit took the permission from the role as a whole, whatever its limits were. */
function isDeselected(
  permission: WorkspacePermission,
  original: WorkspaceGrant[],
  edited: WorkspaceGrant[],
): boolean {
  // Transitions are removed one by one, so somebody else's new one stays.
  if (permission === "work_item.transition") return false;
  const isOfPermission = (grant: WorkspaceGrant): boolean => grant.permission === permission;
  return original.some(isOfPermission) && !edited.some(isOfPermission);
}

function withoutGrants(grants: WorkspaceGrant[], excluded: WorkspaceGrant[]): WorkspaceGrant[] {
  return grants.filter((grant) => !excluded.some((other) => isSameGrant(grant, other)));
}

function isSameGrant(one: WorkspaceGrant, other: WorkspaceGrant): boolean {
  return (
    one.permission === other.permission &&
    one.condition === other.condition &&
    one.target === other.target
  );
}

/** Repeats on `current` what turned the IDs in `original` into `edited`. */
export function repeatRoleEdits(original: string[], edited: string[], current: string[]): string[] {
  const kept = current.filter((id) => edited.includes(id) || !original.includes(id));
  const added = edited.filter((id) => !original.includes(id) && !current.includes(id));
  return [...kept, ...added];
}

export function areSameRoles(some: string[], others: string[]): boolean {
  return some.length === others.length && some.every((id) => others.includes(id));
}

/** Whether the API refused an assignment for its choice of roles, for example because one was deleted. */
export function isRoleRejection(error: unknown): boolean {
  return rejectedFields(error).some((field) => field.endsWith("roleIds"));
}
