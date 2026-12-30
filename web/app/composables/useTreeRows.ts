import type { Component } from "vue";

import { treeMessages } from "~/messages/tree";

interface RowContent {
  id: string;
  label: string;
  /** Absent for the note in an empty branch. */
  icon?: Component;
  /** Absent for what the user cannot open. */
  path?: string;
  /** Absent for a list, which never contains anything, and for a page without pages below. */
  isExpanded?: boolean;
  /** Whether there is something that the user can do with it. */
  hasMenu: boolean;
  /** Whether the user can put a new folder, list or page into it. */
  canCreate: boolean;
  /** What the row stands for. Absent for a feature and for the note in an empty branch. */
  entry?: TreeEntry;
}

/** The menu of a row: everything that it offers, or only what can be created in it. */
export type TreeMenuKind = "all" | "create";

/** One line of the tree in the navigation. */
export interface TreeRow extends RowContent {
  /** The row of the branch that this is in. */
  parentId?: string;
  /** This and the next start at 1. */
  level: number;
  position: number;
  siblingCount: number;
}

/**
 * The visible lines of the tree of the open workspace, from top to bottom. Archived projects are left out,
 * except for the open one.
 */
export function useTreeRows(): ComputedRef<TreeRow[]> {
  const { locale } = useLocale();
  const messages = useMessages(treeMessages);
  const workspace = useOpenWorkspace();
  const { tree } = useWorkspaceTree();
  const { isExpanded } = useTreeBranches();
  const { nameEntry } = useTreeNames();
  const openEntry = useOpenTreeEntry();

  function toContent(known: WorkspaceTree, slug: string, entry: TreeEntry): RowContent {
    return {
      id: entry.id,
      label: nameEntry(entry),
      icon: findEntryIcon(entry),
      path: findEntryPath(slug, entry),
      isExpanded: canUnfold(known, entry) ? isExpanded(entry.id) : undefined,
      hasMenu: !entry.isPathOnly,
      canCreate: canCreateIn(known, entry),
      entry,
    };
  }

  function listFeatures(known: WorkspaceTree, slug: string, project: TreeEntry): RowContent[] {
    const { identifier } = known.projects.find(({ id }) => id === project.id) ?? {};
    if (!identifier) return [];
    const projectPath = toProjectPath(slug, { id: project.id, identifier });
    return known.featuresOf(project.id).map(({ key }) => {
      const { label, icon, path = "" } = PROJECT_FEATURES[key];
      const id = `${project.id}:${key}`;
      return {
        id,
        label: label[locale.value],
        icon,
        path: projectPath + path,
        hasMenu: false,
        canCreate: false,
      };
    });
  }

  /** What an open branch shows. An empty one says so. */
  function listContents(known: WorkspaceTree, slug: string, branch: TreeEntry): RowContent[] {
    const features = branch.kind === "project" ? listFeatures(known, slug, branch) : [];
    const entries = known.childrenOf(branch.id).map((entry) => toContent(known, slug, entry));
    if (features.length + entries.length > 0) return [...features, ...entries];
    const label = messages.value.navigation.emptyBranch;
    return [{ id: `${branch.id}:empty`, label, hasMenu: false, canCreate: false }];
  }

  /** `siblings`, each followed by what is visible below it. */
  function toRows(
    known: WorkspaceTree,
    slug: string,
    siblings: RowContent[],
    level = 1,
    parentId?: string,
  ): TreeRow[] {
    return siblings.flatMap((content, index) => {
      const siblingCount = siblings.length;
      const row = { ...content, parentId, level, position: index + 1, siblingCount };
      if (!content.isExpanded || !content.entry) return [row];
      const contents = listContents(known, slug, content.entry);
      return [row, ...toRows(known, slug, contents, level + 1, content.id)];
    });
  }

  return computed(() => {
    const known = tree.value;
    if (!known || !workspace.value) return [];
    const { slug } = workspace.value;
    const openProjectId = openEntry.value?.projectId;
    const projects = known.projects
      .filter((project) => isShownProject(project, openProjectId))
      .map((project) => toContent(known, slug, project));
    return toRows(known, slug, projects);
  });
}

/**
 * A project or folder always unfolds, and says so when it is empty. A page does so only when there are
 * pages below it.
 */
function canUnfold(known: WorkspaceTree, { kind, id }: TreeEntry): boolean {
  if (kind === "page") return known.childrenOf(id).length > 0;
  return kind !== "list";
}
