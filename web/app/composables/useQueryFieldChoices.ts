import { statusCategoryMessages } from "~/messages/statusCategories";
import { workItemFilterMessages } from "~/messages/workItemFilters";

/** Where the work items of a query are. It has at most one of these, and none for the whole workspace. */
export interface QueryPlace {
  projectId?: string;
  /** With everything below it. */
  folderId?: string;
  listId?: string;
}

/** Something that a field can have, by the value that a condition holds. */
export interface FieldChoice {
  value: string;
  name: string;
  color?: string;
  /** Only of a status. */
  status?: WorkItem["status"];
  /** What tells it from others with the same name, such as the project of a label. */
  place?: string;
}

interface FieldChoices {
  /** What is known of each value, in the same order. */
  choices: ComputedRef<readonly FieldChoice[] | undefined>;
  /** The text of each value, in the order to show them. `undefined` until they are loaded. */
  options: ComputedRef<Record<string, string> | undefined>;
  /** Why nothing is loaded, for `<LoadFailure>`. */
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

interface LoadedChoices {
  choices: ComputedRef<readonly FieldChoice[] | undefined>;
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}

/**
 * What a condition about `field` can name, for the kinds `choice` and `person`. Me is not among them. Call it
 * for one field only, because it loads what that needs.
 */
export function useQueryFieldChoices(
  workspaceId: string,
  place: QueryPlace,
  field: QueryField,
): FieldChoices {
  const messages = useMessages(workItemFilterMessages);
  const { choices, failure, reload } = useChoicesOf(workspaceId, place, field);

  function nameChoice({ name, place: where }: FieldChoice): string {
    return where ? messages.value.valueIn(name, where) : name;
  }

  return {
    choices,
    options: computed(
      () =>
        choices.value &&
        Object.fromEntries(choices.value.map((choice) => [choice.value, nameChoice(choice)])),
    ),
    failure,
    reload,
  };
}

function useChoicesOf(workspaceId: string, place: QueryPlace, field: QueryField): LoadedChoices {
  if (field.kind === "person") return usePeople(workspaceId);
  if (field.custom) return useOptions(field.custom);
  switch (field.key) {
    case "status.effect":
      return useStatusEffects();
    case "type":
      return useCatalogChoices(useWorkItemTypes(workspaceId));
    case "priority":
      return useCatalogChoices(useWorkItemPriorities(workspaceId));
    case "status":
      return useStatuses(workspaceId, place);
    case "labels":
      return useLabels(workspaceId, place);
    case "project":
      return useProjects();
    default:
      return useLists(place);
  }
}

const ALREADY_LOADED = { failure: computed(() => undefined), reload: () => Promise.resolve() };

function useOptions({ config }: CustomField): LoadedChoices {
  const choices = config.options.map(({ id, name, color }) => ({ value: id, name, color }));
  return { choices: computed(() => choices), ...ALREADY_LOADED };
}

function useStatusEffects(): LoadedChoices {
  const messages = useMessages(statusCategoryMessages);
  const choices = computed(() =>
    Object.entries(messages.value.effects).map(([value, name]) => ({ value, name })),
  );
  return { choices, ...ALREADY_LOADED };
}

function useCatalogChoices({
  entries,
  failure,
  reload,
}: {
  entries: ComputedRef<readonly (CatalogEntry & { color?: string })[] | undefined>;
  failure: ComputedRef<unknown>;
  reload(): Promise<void>;
}): LoadedChoices {
  const choices = computed(() =>
    entries.value?.map(({ id, name, color }) => ({ value: id, name, color })),
  );
  return { choices, failure, reload };
}

/** Every member, because somebody can be assigned in one list and not in another. */
function usePeople(workspaceId: string): LoadedChoices {
  const { people, failure, reload } = useAssignablePeople(workspaceId, () => undefined);
  const choices = computed(() =>
    people.value?.map(({ id, name, email }) => ({ value: id, name, place: email })),
  );
  return { choices, failure, reload };
}

function useProjects(): LoadedChoices {
  const { tree, failure, reload } = useWorkspaceTree();
  const choices = computed(
    () =>
      tree.value &&
      listProjects(tree.value, {}).flatMap((project) =>
        project.isPathOnly ? [] : { value: project.id, name: project.name },
      ),
  );
  return { choices, failure, reload };
}

function useLists(place: QueryPlace): LoadedChoices {
  const { tree, failure, reload } = useWorkspaceTree();
  const choices = computed(() => {
    const { value: current } = tree;
    return (
      current &&
      listProjects(current, place).flatMap((project) =>
        listsOf(current, project, place).map(({ id, name }) => ({
          value: id,
          name,
          place: project.isPathOnly ? undefined : project.name,
        })),
      )
    );
  });
  return { choices, failure, reload };
}

/** The labels of every project in the place. Each project has its own. */
function useLabels(workspaceId: string, place: QueryPlace): LoadedChoices {
  const { $api } = useNuxtApp();
  return usePerProject(workspaceId, place, "labels", async (project) => {
    // Whoever sees only a folder in it may not read its labels.
    if (project.isPathOnly) return [];
    const params = { path: { workspaceId, projectId: project.id } };
    const { labels } = await unwrap(
      $api.GET("/api/v1/workspaces/{workspaceId}/projects/{projectId}/work-item-settings", {
        params,
      }),
    );
    return labels.map(({ id, name, color }) => ({ value: id, name, color, place: project.name }));
  });
}

/**
 * The statuses of every workflow in the place. Only some members may list the workflows, but whoever sees a
 * list may read that of the list, so this asks at one list for each of them.
 */
function useStatuses(workspaceId: string, place: QueryPlace): LoadedChoices {
  const { loadListWorkflow } = useWorkflowRequests(workspaceId);
  return usePerProject(workspaceId, place, "statuses", async (project, tree) => {
    const lists = listsOf(tree, project, place);
    const onePerWorkflow = new Map(lists.map((list) => [list.workflowId, list]));
    const answers = await Promise.all(
      [...onePerWorkflow.values()].map(({ id }) => loadListWorkflow(id)),
    );
    return answers.flatMap(({ workflow }) =>
      (workflow?.statuses ?? []).map(({ id, name, color, effect }) => ({
        value: id,
        name,
        color,
        status: { name, color, effect },
        place: workflow?.name,
      })),
    );
  });
}

/** How many projects are asked at the same time. */
const PROJECTS_AT_ONCE = 10;

/** Collects what `load` finds in each project of the place, once for each value. */
function usePerProject(
  workspaceId: string,
  place: QueryPlace,
  what: string,
  load: (project: ProjectEntry, tree: WorkspaceTree) => Promise<FieldChoice[]>,
): LoadedChoices {
  const { tree, failure: treeFailure, reload: reloadTree } = useWorkspaceTree();
  const where = place.listId ?? place.folderId ?? place.projectId ?? "";

  const { data, error, refresh } = useAsyncData(
    `workspace:${workspaceId}:query-choices:${what}:${where}`,
    async (): Promise<FieldChoice[] | undefined> => {
      const { value: current } = tree;
      if (!current) return undefined;
      const projects = listProjects(current, place);
      const found = new Map<string, FieldChoice>();
      for (let start = 0; start < projects.length; start += PROJECTS_AT_ONCE) {
        const asked = projects.slice(start, start + PROJECTS_AT_ONCE);
        const answers = await Promise.all(asked.map((project) => load(project, current)));
        for (const choice of answers.flat()) found.set(choice.value, choice);
      }
      return withoutSinglePlace([...found.values()]);
    },
    { deep: false, watch: [() => tree.value !== undefined] },
  );

  return {
    choices: computed(() => data.value),
    failure: computed(() => treeFailure.value ?? error.value?.cause),
    async reload() {
      if (treeFailure.value) await reloadTree();
      else await refresh();
    },
  };
}

/** The place says nothing when all have the same one. */
function withoutSinglePlace(choices: readonly FieldChoice[]): FieldChoice[] {
  const places = new Set(choices.map(({ place }) => place));
  return choices.map((choice) => (places.size > 1 ? choice : { ...choice, place: undefined }));
}

/** The projects of the place, also those in which the user sees only a folder or list. */
function listProjects(tree: WorkspaceTree, place: QueryPlace): readonly ProjectEntry[] {
  const nodeId = place.listId ?? place.folderId;
  const projectId = nodeId ? tree.find(nodeId)?.projectId : place.projectId;
  return projectId ? tree.projects.filter(({ id }) => id === projectId) : tree.projects;
}

/** The lists of the project that the user can open, only those in the place. */
function listsOf(tree: WorkspaceTree, project: ProjectEntry, place: QueryPlace): ReachedNode[] {
  const nodeId = place.listId ?? place.folderId;
  return listBranch(tree, (nodeId && tree.find(nodeId)) || project)
    .filter(isReachedNode)
    .filter(({ kind }) => kind === "list");
}
