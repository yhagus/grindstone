import type { Component } from "vue";

import type { components } from "../generated/api";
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

/** A project, folder or list that the user can open. */
export interface ReachedEntry extends EntryPlace {
  isPathOnly: false;
  name: string;
  /** The name of an icon, for `findTreeIcon()`. Empty for the default one. */
  icon: string;
  /** Send it with a change, exactly as received. */
  updatedAt: string;
  /** Only of a project. */
  identifier?: string;
  /** Only of an archived project. */
  archivedAt?: string;
}

/** A folder or list that the user can open. */
export interface ReachedNode extends ReachedEntry {
  kind: NodeKind;
  containerId: string;
}

export type TreeEntry = PathEntry | ReachedEntry;

/** The projects, folders and lists of one workspace that the user finds there. */
export interface WorkspaceTree {
  workspaceId: string;
  projects: readonly TreeEntry[];
  find(id: string): TreeEntry | undefined;
  /** What is directly in a project or folder, in order. */
  childrenOf(id: string): readonly TreeEntry[];
  /** The way to an entry, from its project down to what directly holds it. */
  ancestorsOf(id: string): TreeEntry[];
  /** The features of a project that have a screen and are open to its members, in its order. */
  featuresOf(projectId: string): readonly ProjectFeature[];
}

/** Prepares an answer of the API for quick lookups. `features` holds those of each project by its ID. */
export function buildWorkspaceTree(
  workspaceId: string,
  answer: TreeAnswer,
  features: ReadonlyMap<string, readonly ProjectFeature[]>,
): WorkspaceTree {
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
    featuresOf: (projectId) => features.get(projectId) ?? [],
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

function readProject(project: AnsweredProject): TreeEntry {
  const { id, permissions, pathOnly, name, icon = "", updatedAt, identifier, archivedAt } = project;
  const place = { id, kind: "project", projectId: id, permissions } as const;
  // A path comes without a name and a revision.
  if (pathOnly || name === undefined || updatedAt === undefined) {
    return { ...place, isPathOnly: true };
  }
  return { ...place, isPathOnly: false, name, icon, updatedAt, identifier, archivedAt };
}

function readNode(node: AnsweredNode): TreeEntry {
  const { id, kind, projectId, parentId, permissions, pathOnly, name, icon = "", updatedAt } = node;
  const place = { id, kind, projectId, containerId: parentId || projectId, permissions };
  if (pathOnly || name === undefined || updatedAt === undefined) {
    return { ...place, isPathOnly: true };
  }
  return { ...place, isPathOnly: false, name, icon, updatedAt };
}

/** The icon of an entry. What is path only shows the default one of its kind. */
export function findEntryIcon(entry: TreeEntry): Component {
  return findTreeIcon(entry.kind, entry.isPathOnly ? undefined : entry.icon);
}

/** Archived projects are left out of the navigation, except for the one of the open page. */
export function isShownProject(project: TreeEntry, openProjectId: string | undefined): boolean {
  return project.isPathOnly || !project.archivedAt || project.id === openProjectId;
}

export function isReachedNode(entry: TreeEntry): entry is ReachedNode {
  return !entry.isPathOnly && entry.kind !== "project" && entry.containerId !== undefined;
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
  const project = tree.find(entry.projectId);
  const isArchived = project?.isPathOnly === false && project.archivedAt !== undefined;
  return !isArchived && entry.permissions.includes(permission);
}
