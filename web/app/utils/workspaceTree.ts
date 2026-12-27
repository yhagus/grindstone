import type { Component } from "vue";

import type { components } from "../generated/api";
import { listOpenFeatures, PROJECT_FEATURES } from "./projectFeatures";
import type { ProjectFeature } from "./projectFeatures";
import { findTreeIcon } from "./treeIcons";
import type { WorkspacePermission } from "./workspaceRoles";

type TreeAnswer = components["schemas"]["v1Tree"];
type AnsweredProject = components["schemas"]["TreeProject"];
type AnsweredNode = components["schemas"]["TreeNode"];

/** What a project can hold at any depth. */
export type NodeKind = AnsweredNode["kind"];
export type TreeEntryKind = "project" | NodeKind;

interface EntryPlace {
  id: string;
  kind: TreeEntryKind;
  projectId: string;
  /** The project or folder that directly holds it. Absent for a project. */
  containerId?: string;
  /** What the user may do there. */
  permissions: readonly WorkspacePermission[];
}

/** Only leads to something that the user may see. Nothing else is known about it. */
export interface PathEntry extends EntryPlace {
  isPathOnly: true;
}

/** What is known about a project, folder or list that the user can open. */
interface ReachedPlace extends EntryPlace {
  isPathOnly: false;
  name: string;
  /** The name of an icon, for `findTreeIcon()`. Empty for the default one. */
  icon: string;
  /** Whether only roles in it count there: a private project or a restricted folder. */
  isRestricted: boolean;
  /** Send it with a change, exactly as received. */
  updatedAt: string;
}

/** A project that the user can open. */
export interface ReachedProject extends ReachedPlace {
  kind: "project";
  identifier: string;
  /** Only of an archived one. */
  archivedAt?: string;
}

/** A folder or list that the user can open. */
export interface ReachedNode extends ReachedPlace {
  kind: NodeKind;
  containerId: string;
  /** The workflow that a list has of its own. Empty while it follows its project, and for a folder. */
  workflowId: string;
}

export type ReachedEntry = ReachedProject | ReachedNode;

export type ProjectEntry = PathEntry | ReachedProject;
export type TreeEntry = PathEntry | ReachedEntry;

/** The projects, folders and lists of one workspace that the user finds there. */
export interface WorkspaceTree {
  workspaceId: string;
  projects: readonly ProjectEntry[];
  find(id: string): TreeEntry | undefined;
  /** What is directly in a project or folder, in order. */
  childrenOf(id: string): readonly TreeEntry[];
  /** The way to an entry, from its project down to what directly holds it. */
  ancestorsOf(id: string): TreeEntry[];
  /** The features of a project that have a screen and are open to its members, in its order. */
  featuresOf(projectId: string): readonly ProjectFeature[];
}

/** Prepares an answer of the API for quick lookups. */
export function buildWorkspaceTree(workspaceId: string, answer: TreeAnswer): WorkspaceTree {
  const features = new Map(answer.projects.map((project) => [project.id, project.features]));
  const projects = answer.projects.map(readProject);
  const nodes = answer.nodes.map(readNode);
  const entries = new Map<string, TreeEntry>();
  const children = new Map<string, TreeEntry[]>();

  for (const entry of [...projects, ...nodes]) {
    entries.set(entry.id, entry);
    if (!entry.containerId) continue;
    const siblings = children.get(entry.containerId);
    if (siblings) siblings.push(entry);
    else children.set(entry.containerId, [entry]);
  }

  const find = (id: string) => entries.get(id);
  return {
    workspaceId,
    projects,
    find,
    childrenOf: (id) => children.get(id) ?? [],
    ancestorsOf: (id) => listAncestors(find, id),
    featuresOf: (projectId) =>
      listOpenFeatures(features.get(projectId) ?? []).filter(
        ({ key }) => PROJECT_FEATURES[key].path,
      ),
  };
}

/** The way to the entry `id`, from its project down to what directly holds it. */
export function listAncestors(find: WorkspaceTree["find"], id: string): TreeEntry[] {
  const ancestors: TreeEntry[] = [];
  let containerId = find(id)?.containerId;
  while (containerId) {
    const container = find(containerId);
    if (!container) break;
    ancestors.push(container);
    containerId = container.containerId;
  }
  return ancestors.toReversed();
}

/** `entry` and everything below it, in the order of the tree. */
export function listBranch(tree: WorkspaceTree, entry: TreeEntry): TreeEntry[] {
  return [entry, ...tree.childrenOf(entry.id).flatMap((child) => listBranch(tree, child))];
}

/** Everything in `projects`, which are all of `tree` unless given, in its order. */
export function listEntries(tree: WorkspaceTree, projects = tree.projects): TreeEntry[] {
  return projects.flatMap((project) => listBranch(tree, project));
}

function readProject(project: AnsweredProject): ProjectEntry {
  const { id, permissions, pathOnly, name, icon = "", updatedAt, identifier, archivedAt } = project;
  const place = { id, kind: "project", projectId: id, permissions } as const;
  // A path comes without a name, an identifier and a revision.
  if (pathOnly || name === undefined || identifier === undefined || updatedAt === undefined) {
    return { ...place, isPathOnly: true };
  }
  return {
    ...place,
    isPathOnly: false,
    name,
    icon,
    isRestricted: project.visibility === "private",
    updatedAt,
    identifier,
    archivedAt,
  };
}

function readNode(node: AnsweredNode): TreeEntry {
  const { id, kind, projectId, parentId, permissions, pathOnly, name, icon = "", updatedAt } = node;
  const isRestricted = node.restricted ?? false;
  const place = { id, kind, projectId, containerId: parentId || projectId, permissions };
  if (pathOnly || name === undefined || updatedAt === undefined) {
    return { ...place, isPathOnly: true };
  }
  const { workflowId = "" } = node;
  return { ...place, isPathOnly: false, name, icon, isRestricted, updatedAt, workflowId };
}

/** The icon of an entry. What is path only shows the default one of its kind. */
export function findEntryIcon(entry: TreeEntry): Component {
  return findTreeIcon(entry.kind, entry.isPathOnly ? undefined : entry.icon);
}

/** Archived projects are left out of the navigation, except for the one of the open page. */
export function isShownProject(project: ProjectEntry, openProjectId: string | undefined): boolean {
  return project.isPathOnly || !project.archivedAt || project.id === openProjectId;
}

export function isReachedNode(entry: TreeEntry): entry is ReachedNode {
  return !entry.isPathOnly && entry.kind !== "project";
}

/** The address of an entry in the workspace at `slug`, or `undefined` when the user cannot open it. */
export function findEntryPath(slug: string, entry: TreeEntry): string | undefined {
  if (entry.isPathOnly) return undefined;
  if (entry.kind === "project") return `/${slug}/projects/${entry.identifier}`;
  return toNodePath(slug, entry.kind, entry.id);
}

/** The address of a folder or list. It stays the same wherever that moves. */
export function toNodePath(slug: string, kind: NodeKind, id: string): string {
  return kind === "folder" ? `/${slug}/folders/${id}` : `/${slug}/lists/${id}`;
}

/** Whether the user can put a new folder or list into `entry`. */
export function canCreateIn(tree: WorkspaceTree, entry: TreeEntry): boolean {
  if (entry.isPathOnly || entry.kind === "list") return false;
  return isPermitted(tree, entry, "folder.create") || isPermitted(tree, entry, "list.create");
}

/**
 * Whether to offer something that needs `permission` at `entry`. Nothing changes in an archived project.
 * The API checks every request itself.
 */
export function isPermitted(
  tree: WorkspaceTree,
  entry: TreeEntry,
  permission: WorkspacePermission,
): boolean {
  return !findArchivedProject(tree, entry) && entry.permissions.includes(permission);
}

/** The project of `entry` when it is archived. Of a project that is path only, nobody knows. */
export function findArchivedProject(
  tree: WorkspaceTree,
  entry: TreeEntry,
): ReachedProject | undefined {
  const project = tree.find(entry.projectId);
  if (!project || project.isPathOnly || project.kind !== "project") return undefined;
  return project.archivedAt ? project : undefined;
}

/** Whether the user may move `entry` to the Trash, also in an archived project. */
export function canTrash(entry: TreeEntry): boolean {
  return entry.permissions.includes(`${entry.kind}.delete`);
}

/**
 * Whether the user may assign roles at `entry`, also in an archived project. Changes of access are the
 * ones that stay possible there.
 */
export function canAssignIn(entry: TreeEntry): boolean {
  return entry.permissions.includes("membership.assign_roles");
}

/** Whether the user may assign roles in at least one project or folder. */
export function canAssignSomewhere(tree: WorkspaceTree): boolean {
  return holdsSomewhere(tree, ["membership.assign_roles"]);
}

/** Whether the user has one of `permissions` in at least one project, folder or list, also an archived one. */
export function holdsSomewhere(
  tree: WorkspaceTree,
  permissions: readonly WorkspacePermission[],
): boolean {
  return listEntries(tree).some((entry) =>
    permissions.some((permission) => entry.permissions.includes(permission)),
  );
}
