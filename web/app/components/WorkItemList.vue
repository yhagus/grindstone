<script setup lang="ts">
import { CircleAlert, List, Columns3 } from "@lucide/vue";

import type { components } from "~/generated/api";
import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemMessages } from "~/messages/workItems";

/**
 * The work items that the user may view, the newest first: those of a list, of a project or of the whole
 * workspace, without the archived ones or those alone. The address keeps this choice, the search, the filter,
 * the order, the page and the open work item, which `<WorkItemFrame>` shows.
 * The user can choose several, also from different pages, for `<WorkItemBulkActions>`.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place?: { projectId: string } | { list: ReachedNode };
}>();

type Filter = "active" | "archived";

const { $api } = useNuxtApp();
const route = useRoute();
const router = useRouter();
const messages = useMessages(workItemMessages);
const moveTexts = useMessages(workItemMoveMessages);
const filterTexts = useMessages(workItemFilterMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const { tree } = useWorkspaceTree();
const { entries: types } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);

const catalog = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map((entry) => [entry.id, entry]));
});

const board = computed(() => route.query.view === "board");
function changeView(view: "list" | "board"): void {
  void router.replace({ query: { ...route.query, view: view === "board" ? view : undefined } });
}

const search = computed<string>({
  get: () => (typeof route.query.search === "string" ? route.query.search : ""),
  set: (text) => {
    void router.replace({ query: { ...route.query, search: text || undefined, page: undefined } });
  },
});
const filter = computed<Filter>({
  get: () => (route.query.show === "archived" ? "archived" : "active"),
  set: (chosen) => {
    const show = chosen === "archived" ? chosen : undefined;
    void router.replace({ query: { ...route.query, show, page: undefined } });
  },
});
const shownPage = computed<number>({
  get: () => {
    const asked = Number(route.query.page);
    return Number.isInteger(asked) && asked > 1 ? asked : 1;
  },
  set: (chosen) => {
    void router.replace({
      query: { ...route.query, page: chosen > 1 ? String(chosen) : undefined },
    });
  },
});
const { expression, isUnreadable, sorts } = useWorkItemQueryAddress();
const emptyText = computed(() => {
  const { noMatch, empty } = messages.value.list;
  return (search.value || expression.value ? noMatch : empty)[filter.value];
});

// Values, because another object with the same place must not load the list again.
const projectId = computed(() =>
  props.place && "projectId" in props.place ? props.place.projectId : undefined,
);
// The list page keys this component by list, so a different workflow starts a new instance.
const currentList = props.place && "list" in props.place ? props.place.list : undefined;
const listId = currentList?.id;
const workflow = currentList
  ? useListWorkflow(props.workspace.id, () => {
      return props.place && "list" in props.place ? props.place.list : currentList;
    }).effective
  : undefined;
const listKey = `workspace:${props.workspace.id}:work-items:${projectId.value ?? listId ?? ""}`;
const load = computed(() => {
  const query = {
    projectId: projectId.value,
    listId,
    query: search.value || undefined,
    archived: filter.value === "archived",
    filter: expression.value,
    sorts: [...sorts.value],
    timeZone: readDeviceTimeZone(),
  };
  const params = { path: { workspaceId: props.workspace.id } };
  return createCursorPages((part) => {
    const body = { ...query, ...part };
    return unwrap($api.POST("/api/v1/workspaces/{workspaceId}/work-item-query", { params, body }));
  });
});
const failure = shallowRef<unknown>();
const problems = computed(() => readQueryProblems(failure.value));

function findListName(item: WorkItem): string | undefined {
  if (listId) return undefined;
  const list = tree.value?.find(item.listId);
  return list?.isPathOnly === false ? list.name : undefined;
}

const frame = useTemplateRef("frame");
const pages = useTemplateRef("pages");
const openFrame = useTemplateRef("openFrame");
const items = shallowRef<readonly WorkItem[]>([]);
const selection = useWorkItemSelection(props.workspace.id, items);
const { chosen, isChosen, isFull, setChosen } = selection;
const rights = useWorkItemRights(props.workspace.id, Object.values(TASK_PERMISSIONS), () => [
  ...items.value,
  ...chosen.value,
]);
/** Only what the user can do something with. */
const selectable = computed(() =>
  items.value.filter(
    (item) =>
      canMoveItem(tree.value, item) ||
      Object.values(TASK_PERMISSIONS).some((permission) => rights.can(permission, item)),
  ),
);

function canChoose(item: WorkItem): boolean {
  return isChosen(item.id) || selectable.value.includes(item);
}

function focusItem(itemId: string | undefined): void {
  const link = frame.value?.querySelector<HTMLElement>(`[data-item-id="${itemId}"]`);
  if (link) link.focus();
  else document.getElementById("main-content")?.focus({ preventScroll: true });
}

const columns = computed(() => {
  const order = { not_started: 0, in_progress: 1, completed: 2, cancelled: 3 };
  const groups = new Map<string, { id: string; status: WorkItem["status"]; items: WorkItem[] }>();
  // A single list has a defined order, including statuses with no cards on this page.
  const statuses = workflow?.value?.workflow?.statuses;
  for (const status of statuses ?? []) groups.set(status.id, { id: status.id, status, items: [] });
  for (const item of items.value) {
    const group = groups.get(item.statusId) ?? {
      id: item.statusId,
      status: item.status,
      items: [],
    };
    group.items.push(item);
    groups.set(item.statusId, group);
  }
  if (statuses) return [...groups.values()];
  return [...groups.values()].toSorted(
    (a, b) =>
      order[a.status.effect] - order[b.status.effect] || a.status.name.localeCompare(b.status.name),
  );
});
const browsingOrder = computed(() =>
  board.value ? columns.value.flatMap((column) => column.items) : items.value,
);
const { openKey, selectedId, select, navigation } = useWorkItemBrowsing(
  props.workspace.id,
  browsingOrder,
  focusItem,
);

const created = useCreatedWorkItem();
watch(created, (item) => {
  const isHere =
    (!projectId.value || item?.projectId === projectId.value) &&
    (!listId || item?.listId === listId);
  // A new work item appears at the start.
  if (item && isHere) void pages.value?.showFirstPage();
});
</script>

<template>
  <div ref="frame" class="space-y-3">
    <div class="flex min-h-9 gap-4 border-b">
      <button
        v-for="view in ['list', 'board'] as const"
        :key="view"
        type="button"
        class="-mb-px flex touch-target items-center gap-1 border-b-2 border-transparent px-1 py-2 text-xs font-semibold text-muted-foreground hover:text-foreground aria-pressed:border-foreground aria-pressed:text-foreground"
        :aria-pressed="board === (view === 'board')"
        @click="changeView(view)"
      >
        <component
          :is="view === 'list' ? List : Columns3"
          class="size-4 text-theme hover:text-theme-hover"
          aria-hidden="true"
        />{{ messages.list.views[view] }}
      </button>
    </div>
    <div class="-mt-3 flex min-h-[41px] flex-wrap items-center justify-between gap-2 border-b py-1">
      <SearchForm
        compact
        v-model="search"
        :label="messages.list.search.label"
        :submit="messages.list.search.submit"
      />
      <ChoiceGroup
        compact
        v-model="filter"
        :name="messages.list.filter"
        :options="messages.list.filters"
      />
    </div>
    <WorkItemQueryControls
      v-model:expression="expression"
      v-model:sorts="sorts"
      :workspace-id="workspace.id"
      :place="{ projectId, listId }"
      :problems="problems"
    />
    <Alert v-if="isUnreadable">
      <CircleAlert aria-hidden="true" />
      <AlertDescription class="space-y-2">
        <p>{{ filterTexts.unreadable }}</p>
        <Button
          type="button"
          variant="outline"
          class="touch-target"
          @click="expression = undefined"
        >
          {{ filterTexts.dropUnreadable }}
        </Button>
      </AlertDescription>
    </Alert>
    <WorkItemBulkActions
      :workspace="workspace"
      :selection="selection"
      :selectable="selectable"
      :rights="rights"
      :open-item="openFrame?.openItem"
      :has-unsaved-input="openFrame?.hasUnsavedEdits ?? false"
      @changed="pages?.checkAgain()"
    />
    <PagedList
      ref="pages"
      v-model:page="shownPage"
      :name="listKey"
      :load="load"
      :empty="emptyText"
      refresh-on-return
      @shown="items = $event"
      @failed="failure = $event"
    >
      <template v-if="problems" #failure>
        <Alert variant="destructive">
          <CircleAlert aria-hidden="true" />
          <AlertDescription>{{ filterTexts.refused }}</AlertDescription>
        </Alert>
      </template>
      <template #summary="{ total }">
        <p v-if="total > 0" role="status" class="text-sm text-muted-foreground">
          {{ messages.list.total(total) }}
          <span v-if="board && total > items.length"> · {{ messages.list.views.page }}</span>
        </p>
      </template>
      <template #empty>
        <p role="status" class="text-muted-foreground">{{ emptyText }}</p>
        <WorkItemCollection v-if="board && columns.length" :items="[]" :columns="columns" />
        <!-- Somebody who looks for a key may not know that it is archived. -->
        <Button
          v-if="search && filter === 'active'"
          type="button"
          variant="outline"
          class="touch-target"
          @click="filter = 'archived'"
        >
          {{ messages.list.searchArchived }}
        </Button>
      </template>
      <template #rows="{ items: rows }">
        <WorkItemCollection v-slot="{ item }" :items="rows" :columns="board ? columns : undefined">
          <div class="flex items-start gap-3" @focusin="select(item.id)">
            <Label v-if="canChoose(item)" class="touch-target justify-center pt-1">
              <Checkbox
                :model-value="isChosen(item.id)"
                :disabled="isFull && !isChosen(item.id)"
                @update:model-value="setChosen([item], $event)"
              />
              <span class="sr-only">{{ moveTexts.selection.choose(nameWorkItem(item)) }}</span>
            </Label>
            <WorkItemRow
              :board="board"
              :item="item"
              :is-selected="item.id === selectedId"
              :catalog="catalog"
              :list-name="findListName(item)"
              class="min-w-0 flex-1"
            />
          </div>
        </WorkItemCollection>
      </template>
    </PagedList>
    <WorkItemFrame
      v-if="openKey && navigation.presentation"
      ref="openFrame"
      :workspace="workspace"
      :item-key="openKey"
      :presentation="navigation.presentation"
      :navigation="navigation"
      @changed="pages?.checkAgain()"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="moveTexts.unsavedChoices" />
  </div>
</template>
