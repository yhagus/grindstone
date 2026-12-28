<script setup lang="ts">
import type { components } from "~/generated/api";
import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemMessages } from "~/messages/workItems";

/**
 * The work items that the user may view, the newest first: those of a list, of a project or of the whole
 * workspace. The address keeps the search, the page and the open work item, which `<WorkItemFrame>` shows.
 * The user can choose several, also from different pages, for `<WorkItemBulkActions>`.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place?: { projectId: string } | { listId: string };
}>();

const { $api } = useNuxtApp();
const route = useRoute();
const router = useRouter();
const messages = useMessages(workItemMessages);
const moveTexts = useMessages(workItemMoveMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const { tree } = useWorkspaceTree();
const { entries: types } = useWorkItemTypes(props.workspace.id);
const { entries: priorities } = useWorkItemPriorities(props.workspace.id);

const names = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map(({ id, name }) => [id, name]));
});

const search = computed<string>({
  get: () => (typeof route.query.search === "string" ? route.query.search : ""),
  set: (text) => {
    void router.replace({ query: { ...route.query, search: text || undefined, page: undefined } });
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
const listKey = `workspace:${props.workspace.id}:work-items:${Object.values(props.place ?? {}).join()}`;
// Values, because another object with the same place must not load the list again.
const projectId = computed(() =>
  props.place && "projectId" in props.place ? props.place.projectId : undefined,
);
const listId = computed(() =>
  props.place && "listId" in props.place ? props.place.listId : undefined,
);
const load = computed(() => {
  const filter = {
    projectId: projectId.value,
    listId: listId.value,
    query: search.value || undefined,
  };
  return (page: number) => {
    const params = { path: { workspaceId: props.workspace.id }, query: { ...filter, page } };
    return unwrap($api.GET("/api/v1/workspaces/{workspaceId}/work-items", { params }));
  };
});

function findListName(item: WorkItem): string | undefined {
  if (listId.value) return undefined;
  const list = tree.value?.find(item.listId);
  return list?.isPathOnly === false ? list.name : undefined;
}

const frame = useTemplateRef("frame");
const pages = useTemplateRef("pages");
const openFrame = useTemplateRef("openFrame");
const items = shallowRef<readonly WorkItem[]>([]);
const selection = useWorkItemSelection(props.workspace.id, items);
const { isChosen, isFull, setChosen } = selection;
/** Only what the user can do something with. */
const selectable = computed(() => items.value.filter((item) => canMoveItem(tree.value, item)));

function canChoose(item: WorkItem): boolean {
  return isChosen(item.id) || selectable.value.includes(item);
}

function focusItem(itemId: string | undefined): void {
  const link = frame.value?.querySelector<HTMLElement>(`[data-item-id="${itemId}"]`);
  if (link) link.focus();
  else document.getElementById("main-content")?.focus({ preventScroll: true });
}

const { openKey, selectedId, select, navigation } = useWorkItemBrowsing(
  props.workspace.id,
  items,
  focusItem,
);

const created = useCreatedWorkItem();
watch(created, (item) => {
  const isHere =
    (!projectId.value || item?.projectId === projectId.value) &&
    (!listId.value || item?.listId === listId.value);
  // A new work item appears at the start.
  if (item && isHere) void pages.value?.showFirstPage();
});
</script>

<template>
  <div ref="frame" class="space-y-5">
    <SearchForm
      v-model="search"
      :label="messages.list.search.label"
      :submit="messages.list.search.submit"
    />
    <WorkItemBulkActions
      :workspace-id="workspace.id"
      :selection="selection"
      :selectable="selectable"
      :open-item="openFrame?.openItem"
      @changed="pages?.checkAgain()"
    />
    <PagedList
      ref="pages"
      v-model:page="shownPage"
      :name="listKey"
      :load="load"
      :empty="search ? messages.list.noMatch : messages.list.empty"
      refresh-on-return
      @shown="items = $event"
    >
      <template #summary="{ total }">
        <p v-if="total > 0" role="status" class="text-sm text-muted-foreground">
          {{ messages.list.total(total) }}
        </p>
      </template>
      <template #default="{ item }">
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
            :item="item"
            :is-selected="item.id === selectedId"
            :names="names"
            :list-name="findListName(item)"
            class="min-w-0 flex-1"
          />
        </div>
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
