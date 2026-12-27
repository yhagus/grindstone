import type { components } from "../generated/api";

export type WorkspaceRole = components["schemas"]["v1WorkspaceRoleView"];
/** A permission that a role gives, limited by a condition and, for some, to one target. */
export type WorkspaceGrant = components["schemas"]["v1WorkspaceGrant"];
export type WorkspacePermission = WorkspaceGrant["permission"];
export type GrantCondition = WorkspaceGrant["condition"];
/** What the API tells about a permission that roles can give. */
export type CatalogPermission = components["schemas"]["v1WorkspacePermissionView"];

/** Each of them lets a member read the roles of the workspace. */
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

/** Whether roles can get the permission here. Transitions need a workflow to choose them from. */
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

/** Repeats on `current` what turned `original` into `edited`. Everything else in `current` stays. */
export function repeatGrantEdits(
  original: WorkspaceGrant[],
  edited: WorkspaceGrant[],
  current: WorkspaceGrant[],
): WorkspaceGrant[] {
  const removed = withoutGrants(original, edited);
  const added = withoutGrants(edited, original);
  return [...withoutGrants(current, [...removed, ...added]), ...added];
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
