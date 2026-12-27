import type { Component } from "vue";

import { treeMessages } from "~/messages/tree";

interface RowContent {
  id: string;
  label: string;
  /** Absent for the note in an empty branch. */
  icon?: Component;
  /** Absent for what the user cannot open. */
  path?: string;
  /** Absent for what never contains anything. */
  isExpanded?: boolean;
  /** What the row stands for. Absent for a feature and for the note in an empty branch. */
  entry?: TreeEntry;
}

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

  function toContent(slug: string, entry: TreeEntry): RowContent {
    return {
      id: entry.id,
      label: nameEntry(entry),
      icon: TREE_ICONS[entry.kind],
      path: findEntryPath(slug, entry),
      isExpanded: entry.kind === "list" ? undefined : isExpanded(entry.id),
      entry,
    };
  }

  function listFeatures(known: WorkspaceTree, slug: string, project: TreeEntry): RowContent[] {
    const projectPath = findEntryPath(slug, project);
    if (!projectPath) return [];
    return known.featuresOf(project.id).map(({ key }) => {
      const { label, icon, path = "" } = PROJECT_FEATURES[key];
      const id = `${project.id}:${key}`;
      return { id, label: label[locale.value], icon, path: projectPath + path };
    });
  }

  /** What an open branch shows. An empty one says so. */
  function listContents(known: WorkspaceTree, slug: string, branch: TreeEntry): RowContent[] {
    const features = branch.kind === "project" ? listFeatures(known, slug, branch) : [];
    const entries = known.childrenOf(branch.id).map((entry) => toContent(slug, entry));
    if (features.length + entries.length > 0) return [...features, ...entries];
    return [{ id: `${branch.id}:empty`, label: messages.value.navigation.emptyBranch }];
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
    if (!tree.value || !workspace.value) return [];
    const { slug } = workspace.value;
    const openProjectId = openEntry.value?.projectId;
    const projects = tree.value.projects
      .filter(
        (project) => project.isPathOnly || !project.archivedAt || project.id === openProjectId,
      )
      .map((project) => toContent(slug, project));
    return toRows(tree.value, slug, projects);
  });
}
