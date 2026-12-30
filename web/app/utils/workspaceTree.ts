import type { Component } from "vue";

import type { components } from "../generated/api";
import { listOpenFeatures, PROJECT_FEATURES } from "./projectFeatures";
import type { ProjectFeature } from "./projectFeatures";
import { findTreeIcon } from "./treeIcons";
import type { WorkspacePermission } from "./workspaceRoles";

type TreeAnswer = components["schemas"]["v1Tree"];
type AnsweredProject = components["schemas"]["TreeProject"];
type AnsweredNode = components["schemas"]["TreeNode"];
type AnsweredPage = components["schemas"]["TreePage"];

/** What a project can hold at any depth. Pages can also hold pages. */
export type NodeKind = AnsweredNode["kind"] | "page";
export type TreeEntryKind = "project" | NodeKind;

export type PageVisibility = components["schemas"]["v1PageView"]["visibility"];

interface EntryPlace {
  id: string;
  kind: TreeEntryKind;
  projectId: string;
  /** The project, folder or page that directly holds it. Absent for a project. */
  containerId?: string;
  /** What the user may do there. */
  permissions: readonly WorkspacePermission[];
}

/**
 * Only leads to something that the user may see. Nothing else is known about it, except of a project whose
 * intake they may use.
 */
export interface PathEntry extends EntryPlace {
  isPathOnly: true;
  name?: string;
  icon?: string;
  identifier?: string;
  archivedAt?: string;
}

/** What is known about a project, folder, list or page that the user can open. */
interface ReachedPlace extends EntryPlace {
  isPathOnly: false;
  /** The title of a page. */
  name: string;
  /** The name of an icon, for `findTreeIcon()`. Empty for the default one. */
  icon: string;
  /**
   * Whether it is closed to some who can open what holds it: a private project, a restricted folder, or a
   * page that is not `inherited`.
   */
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

/** A folder, list or page that the user can open. */
export interface ReachedNode extends ReachedPlace {
  kind: NodeKind;
  containerId: string;
  /** The workflow that a list has of its own. Empty while it follows its project, and for anything else. */
  workflowId: string;
  /** Who can open a page. Always `inherited` for a folder and a list. */
  visibility: PageVisibility;
}

export type ReachedEntry = ReachedProject | ReachedNode;

export type ProjectEntry = PathEntry | ReachedProject;
export type TreeEntry = PathEntry | ReachedEntry;

/** The projects, folders, lists and pages of one workspace that the user finds there. */
export interface WorkspaceTree {
  workspaceId: string;
  projects: readonly ProjectEntry[];
  find(id: string): TreeEntry | undefined;
  /** What is directly in a project, folder or page, in order. The pages follow everything else. */
  childrenOf(id: string): readonly TreeEntry[];
  /** The way to an entry, from its project down to what directly holds it. */
  ancestorsOf(id: string): TreeEntry[];
  /** The features of a project that have a screen and are open to the user, in its order. */
  featuresOf(projectId: string): readonly ProjectFeature[];
}

/** Prepares an answer of the API for quick lookups. */
export function buildWorkspaceTree(workspaceId: string, answer: TreeAnswer): WorkspaceTree {
  const features = new Map(answer.projects.map((project) => [project.id, project.features]));
  const projects = answer.projects.map(readProject);
  const nodes = answer.nodes.map(readNode);
  const pages = answer.pages.map(readPage);
  const entries = new Map<string, TreeEntry>();
  const children = new Map<string, TreeEntry[]>();

  for (const entry of [...projects, ...nodes, ...pages]) {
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
      listOpenFeatures(features.get(projectId) ?? [], find(projectId)?.permissions ?? []).filter(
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

/** `tree` without what is known about the entries with `ids`, which only lead to others from now on. */
export function hideEntries(tree: WorkspaceTree, ids: ReadonlySet<string>): WorkspaceTree {
  function hide(entry: TreeEntry): TreeEntry {
    if (entry.isPathOnly || !ids.has(entry.id)) return entry;
    const { id, kind, projectId, containerId } = entry;
    return { id, kind, projectId, containerId, permissions: [], isPathOnly: true };
  }

  const find = (id: string) => {
    const entry = tree.find(id);
    return entry && hide(entry);
  };
  return {
    ...tree,
    find,
    childrenOf: (id) => tree.childrenOf(id).map(hide),
    ancestorsOf: (id) => listAncestors(find, id),
  };
}

/** `entry` and everything below it, in the order of the tree. */
export function listBranch(tree: WorkspaceTree, entry: TreeEntry): TreeEntry[] {
  return [entry, ...tree.childrenOf(entry.id).flatMap((child) => listBranch(tree, child))];
}

/** Everything in `projects`, which are all of `tree` unless given, in its order. */
export function listEntries(tree: WorkspaceTree, projects = tree.projects): TreeEntry[] {
  return projects.flatMap((project) => listBranch(tree, project));
}

/** The pages that the user can open, in the order of the tree. */
export function listOpenPages(tree: WorkspaceTree): TreeEntry[] {
  return listEntries(tree).filter(({ kind, isPathOnly }) => kind === "page" && !isPathOnly);
}

function readProject(project: AnsweredProject): ProjectEntry {
  const { id, permissions, pathOnly, name, icon = "", updatedAt, identifier, archivedAt } = project;
  const place = { id, kind: "project", projectId: id, permissions } as const;
  // A path has these only when the user may use the intake of the project.
  if (pathOnly || name === undefined || identifier === undefined || updatedAt === undefined) {
    return { ...place, isPathOnly: true, name, icon, identifier, archivedAt };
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
  return {
    ...place,
    isPathOnly: false,
    name,
    icon,
    isRestricted,
    updatedAt,
    workflowId,
    visibility: "inherited",
  };
}

function readPage(page: AnsweredPage): TreeEntry {
  const { id, projectId, parentId, permissions, pathOnly, title, icon = "", updatedAt } = page;
  const place = { id, kind: "page", projectId, containerId: parentId, permissions } as const;
  if (pathOnly || title === undefined || updatedAt === undefined) {
    return { ...place, isPathOnly: true };
  }
  const { visibility = "inherited" } = page;
  return {
    ...place,
    isPathOnly: false,
    name: title,
    icon,
    isRestricted: visibility !== "inherited",
    updatedAt,
    workflowId: "",
    visibility,
  };
}

/** The icon of an entry. One of which only the place is known shows the default one of its kind. */
export function findEntryIcon(entry: TreeEntry): Component {
  return findTreeIcon(entry.kind, entry.icon);
}

/** Archived projects are left out of the navigation, except for the one of the open page. */
export function isShownProject(project: ProjectEntry, openProjectId: string | undefined): boolean {
  return !project.archivedAt || project.id === openProjectId;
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

const NODE_DIRECTORIES: Record<NodeKind, string> = {
  folder: "folders",
  list: "lists",
  page: "pages",
};

/** The address of a folder, list or page. It stays the same wherever that moves. */
export function toNodePath(slug: string, kind: NodeKind, id: string): string {
  return `/${slug}/${NODE_DIRECTORIES[kind]}/${id}`;
}

/** Whether the user can put a new folder, list or page into `entry`. */
export function canCreateIn(tree: WorkspaceTree, entry: TreeEntry): boolean {
  return (["folder", "list", "page"] as const).some((kind) => canAdd(tree, entry, kind));
}

/** Whether the user can put something new of `kind` into `container`. A page holds only pages. */
export function canAdd(tree: WorkspaceTree, container: TreeEntry, kind: NodeKind): boolean {
  if (container.isPathOnly || container.kind === "list") return false;
  if (kind !== "page") {
    return container.kind !== "page" && isPermitted(tree, container, `${kind}.create`);
  }
  // Whoever adds a page also has to be able to open it.
  return (["page.view", "page.create"] as const).every((permission) =>
    isPermitted(tree, container, permission),
  );
}

/** Whether the user can change the name and the icon of `entry`. */
export function canEdit(tree: WorkspaceTree, entry: TreeEntry): boolean {
  return isPermitted(tree, entry, entry.kind === "page" ? "page.edit" : `${entry.kind}.update`);
}

/** Whether the user can choose who opens the page `entry`. */
export function canSharePage(tree: WorkspaceTree, entry: TreeEntry): boolean {
  return entry.kind === "page" && isPermitted(tree, entry, "page.share");
}

/**
 * The page whose audience counts in `container` for a page that inherits: the nearest one that is private or
 * restricted. One that is path only counts too, because the user cannot know more of it. `undefined` when
 * the roles in the project or folder decide.
 */
export function findAudiencePage(
  tree: WorkspaceTree,
  container: TreeEntry | undefined,
): TreeEntry | undefined {
  if (container?.kind !== "page") return undefined;
  return [...tree.ancestorsOf(container.id), container].findLast(
    (entry) => entry.kind === "page" && (entry.isPathOnly || entry.isRestricted),
  );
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

/** Whether the user has one of `permissions` in at least one project, folder, list or page, also an archived one. */
export function holdsSomewhere(
  tree: WorkspaceTree,
  permissions: readonly WorkspacePermission[],
): boolean {
  return listEntries(tree).some((entry) =>
    permissions.some((permission) => entry.permissions.includes(permission)),
  );
}
