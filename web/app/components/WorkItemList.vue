<script setup lang="ts">
import type { components } from "~/generated/api";
import { liveUpdateMessages } from "~/messages/liveUpdates";
import { myWorkMessages } from "~/messages/myWork";
import { workItemFilterMessages } from "~/messages/workItemFilters";
import { workItemMoveMessages } from "~/messages/workItemMoves";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";
import type { WorkItemLayoutControl, WorkItemPlace } from "~/utils/workItemLayouts";

/**
 * The work items that the user may view: those of a list, of a folder with everything below it, of a project, of
 * the whole workspace or of their personal work there, as the open one of its views shows them. Key it by the
 * place. `useOpenView()` keeps the view in the address, and a layout from `WORK_ITEM_LAYOUTS` loads and shows the
 * work items. The open one appears in `<WorkItemFrame>`. The user can choose several for `<WorkItemBulkActions>`.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  place?: { projectId: string } | { folderId: string } | { list: ReachedNode } | { inMyWork: true };
}>();

const messages = useMessages(workItemMessages);
const { can: hasWorkspacePermission } = useWorkspacePermissions(() => props.workspace);
const viewTexts = useMessages(workItemViewMessages);
const moveTexts = useMessages(workItemMoveMessages);
const myWorkTexts = useMessages(myWorkMessages);
const filterTexts = useMessages(workItemFilterMessages);
const liveTexts = useMessages(liveUpdateMessages);
const hasUnsavedEdits = collectUnsavedEdits();
const { tree } = useWorkspaceTree();
const { entries: types, reload: reloadTypes } = useWorkItemTypes(props.workspace.id);
const { entries: priorities, reload: reloadPriorities } = useWorkItemPriorities(props.workspace.id);
const { reload: reloadCustomFields } = useCustomFields(props.workspace.id);
useLiveWorkspace(props.workspace.id);
useLiveReload(
  props.workspace.id,
  () => Promise.all([reloadTypes(), reloadPriorities(), reloadCustomFields()]),
  { requests: 3 },
);

const catalog = computed(() => {
  const choices = [...(types.value ?? []), ...(priorities.value ?? [])];
  return new Map(choices.map((entry) => [entry.id, entry]));
});

// The page keys this component by its place.
const currentList = props.place && "list" in props.place ? props.place.list : undefined;
const place: QueryPlace = {
  projectId: props.place && "projectId" in props.place ? props.place.projectId : undefined,
  folderId: props.place && "folderId" in props.place ? props.place.folderId : undefined,
  listId: currentList?.id,
  inMyWork: props.place && "inMyWork" in props.place ? true : undefined,
};
const name = `workspace:${props.workspace.id}:work-items:${namePlace(place)}`;
const workflow = currentList
  ? useListWorkflow(props.workspace.id, () =>
      props.place && "list" in props.place ? props.place.list : currentList,
    ).effective
  : undefined;

const view = useOpenView(props.workspace.id, place);
const { shown, open, edit, isReady, isFilterUnreadable, failure: viewsFailure } = view;

/** The part `name` of the view, for `v-model`. */
function usePart<Part extends keyof ViewState>(part: Part): WritableComputedRef<ViewState[Part]> {
  return computed({
    get: () => shown[part],
    set: (value) => edit({ [part]: value }),
  });
}
const search = usePart("query");
const expression = usePart("filter");
const sorts = usePart("sorts");
const groupBy = usePart("groupBy");
const properties = usePart("properties");
const links = usePart("ganttLinks");
const show = computed<"active" | "archived">({
  get: () => (shown.archived ? "archived" : "active"),
  set: (chosen) => edit({ archived: chosen === "archived" }),
});

const offeredLayouts = place.inMyWork ? MY_WORK_LAYOUTS : listFields(WORK_ITEM_LAYOUTS);
const layout = computed(() =>
  offeredLayouts.includes(shown.layout) ? shown.layout : DEFAULT_VIEW.layout,
);
const { inMyWork, ...queriedPlace } = place;
const query = computed<WorkItemQuery>(() => ({
  ...queriedPlace,
  myWork: shown.myWork,
  query: shown.query || undefined,
  archived: shown.archived,
  filter: shown.filter,
  sorts: [...shown.sorts],
  timeZone: readDeviceTimeZone(),
}));

const emptyText = computed(() => {
  const { noMatch, empty } = messages.value.list;
  if (search.value || expression.value) return noMatch[show.value];
  if (shown.myWork && !shown.archived) return myWorkTexts.value.empty[shown.myWork];
  return empty[show.value];
});

const failure = shallowRef<unknown>();
/** The custom fields that the API does not show to the user. */
const refusedFields = shallowRef<readonly string[]>([]);
// Another layout loads anew, and what the former one ran into is no longer true.
watch([layout, groupBy], () => {
  failure.value = undefined;
});
const problems = computed(() => readQueryProblems(failure.value));
const refusedText = computed(() => {
  const { filter = [], sorts: refusedSorts = [] } = problems.value ?? {};
  const isOnlyGroup = filter.length + refusedSorts.length === 0;
  return isOnlyGroup ? viewTexts.value.groupBy.refused : filterTexts.value.refused;
});
const brokenProperties = computed(() => {
  const broken = open.value ? listBrokenProperties(open.value) : [];
  return [...new Set([...broken, ...refusedFields.value])].filter((key) =>
    shown.properties?.includes(key),
  );
});
const brokenLinks = computed(() => {
  const broken = open.value && layout.value === "gantt" ? listBrokenLinks(open.value) : [];
  return broken.filter((kindId) => shown.ganttLinks?.some((link) => link.kindId === kindId));
});
const brokenParts = computed(() => {
  const { filter = [], sorts: refusedSorts = [], groupBy: isGroupRefused } = problems.value ?? {};
  const parts = {
    filter: filter.length > 0,
    sorts: refusedSorts.length > 0,
    groupBy: isGroupRefused ?? false,
    properties: brokenProperties.value.length > 0,
    links: brokenLinks.value.length > 0,
  };
  return listFields(parts).filter((part) => parts[part]);
});

function findPlaceName(id: string): string | undefined {
  const entry = tree.value?.find(id);
  return entry?.isPathOnly === false ? entry.name : undefined;
}

const frame = useTemplateRef("frame");
const layoutControl = useTemplateRef<WorkItemLayoutControl>("layoutControl");
const tabs = useTemplateRef("tabs");
const myWork = inMyWork
  ? useMyWorkCounts(props.workspace.id, async () => layoutControl.value?.checkAgain())
  : undefined;
/** Shows what the user's own change made of a work item. */
function showChanged(item: WorkItem): void {
  layoutControl.value?.replaceItem(item);
  myWork?.checkOwnChange();
}
function showBulkChange(): void {
  void layoutControl.value?.checkAgain();
  myWork?.checkOwnChange();
}
const openFrame = useTemplateRef("openFrame");
const places = shallowRef<readonly WorkItemPlace[]>([]);
/** Each work item once, also when it is in several groups. */
const items = computed(() => [
  ...new Map(places.value.map(({ item }) => [item.id, item])).values(),
]);
const readVisibleFields = (): string[] => shownCustomFields.value.map(({ key }) => key);
const selection = useWorkItemSelection(props.workspace.id, items, readVisibleFields);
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
      isBulkEditable(item, canEditProperty) ||
      Object.values(TASK_PERMISSIONS).some((permission) => rights.can(permission, item)),
  ),
);
const selectableIds = computed(() => new Set(selectable.value.map(({ id }) => id)));

/** The link of the work item at that place, which has the focus while the keyboard is there. */
function findLink(placeKey: string): HTMLElement | null | undefined {
  return frame.value?.querySelector<HTMLElement>(
    `[data-place="${CSS.escape(placeKey)}"] [data-item-id]`,
  );
}

const { openKey, selectedKey, select, returnToPlace, navigation } = useWorkItemBrowsing(
  props.workspace.id,
  places,
  {
    hasMoreAfter: (placeKey) => layoutControl.value?.hasMoreAfter(placeKey) ?? false,
    loadMoreAfter: async (placeKey) => layoutControl.value?.loadMoreAfter(placeKey),
    async revealPlace(placeKey) {
      await layoutControl.value?.revealPlace?.(placeKey);
      findLink(placeKey)?.scrollIntoView({ block: "nearest" });
    },
    async focusPlace(placeKey) {
      const { value: control } = layoutControl;
      if (placeKey && control?.focusPlace) return control.focusPlace(placeKey);
      if (placeKey) await layoutControl.value?.revealPlace?.(placeKey);
      const link = placeKey && findLink(placeKey);
      const isRevealed = layoutControl.value?.revealPlace !== undefined;
      if (link) link.focus({ preventScroll: isRevealed });
      else document.getElementById("main-content")?.focus({ preventScroll: true });
    },
  },
);
const heldKey = useHeldPlace(frame, () => (openKey.value ? selectedKey.value : undefined));
watch([heldKey, layoutControl], ([key, control]) => control?.holdPlace?.(key));

const labels = shallowRef<ReadonlyMap<string, FieldChoice>>(new Map());
const describeCustomValue = shallowRef<DescribeCustomValue>(() => undefined);
const { customFields, nameProperty, describeProperty } = useWorkItemPropertyTexts(
  props.workspace.id,
  { catalog, labels, findPlaceName, describeCustomValue },
);
const shownCustomFields = computed(
  () => customFields.value?.filter(({ key }) => shown.properties?.includes(key)) ?? [],
);

function canEditProperty(item: WorkItem, key: string): boolean {
  const project = tree.value?.find(item.projectId);
  const isInArchive =
    Boolean(item.archivedAt) ||
    Boolean(tree.value && project && findArchivedProject(tree.value, project));
  return !isInArchive && isEditableProperty(item, key);
}

provideWorkItemContext({
  workspace: computed(() => props.workspace),
  isSelected: (placeKey) => placeKey === selectedKey.value,
  select,
  canChoose: (item) => isChosen(item.id) || selectableIds.value.has(item.id),
  isChosen,
  isFull,
  setChosen,
  catalog,
  labels,
  nameProperty,
  describeProperty,
  canEditProperty,
  view: shown,
  editView: edit,
  arrangeProperties(keys) {
    properties.value = keys;
  },
  replaceItem: showChanged,
  noticeGone: (item) => void noticeGone(item),
  async leaveOutItem(itemId) {
    layoutControl.value?.forgetItem(itemId);
    await nextTick();
    await returnToPlace();
  },
  statuses: computed(() => workflow?.value?.workflow?.statuses ?? []),
});

function isHere({ projectId, listId }: { projectId: string; listId: string }): boolean {
  if (place.listId) return listId === place.listId;
  if (place.projectId) return projectId === place.projectId;
  return (
    !place.folderId ||
    Boolean(tree.value?.ancestorsOf(listId).some(({ id }) => id === place.folderId))
  );
}
const created = useCreatedWorkItem();
watch(created, (item) => {
  if (item && isHere(item)) void layoutControl.value?.showFirstPage();
});

const { showDialog, openDialog } = useFrameDialogs();

/** The work item that the user was at when they lost access to it. */
const goneKey = ref<string>();
watch(selectedKey, () => {
  goneKey.value = undefined;
});
useItemAccess(props.workspace.id, {
  readIds: () => chosen.value.map(({ id }) => id),
  // A dialog that is open may be taking them away itself, and says so.
  onLost: (itemIds) => selection.drop(itemIds, openDialog.value === undefined),
  onFound: (found) => found.forEach(selection.update),
  readFields: readVisibleFields,
});
async function noticeGone({ key }: WorkItem): Promise<void> {
  // The details explain it for the open one.
  if (openKey.value || openDialog.value) return;
  await nextTick();
  await returnToPlace();
  // The focus selects another one.
  await nextTick();
  goneKey.value = key;
}
const viewTask = ref<ViewTask>("create");
function askAboutView(task: ViewTask): void {
  viewTask.value = task;
  showDialog("saved-view");
}
</script>

<template>
  <div ref="frame" class="space-y-3">
    <WorkItemViewTabs ref="tabs" :view="view" @ask="askAboutView" />
    <WorkItemViewDialog :view="view" :task="viewTask" @focus-tab="tabs?.focusOpenTab()" />
    <LoadFailure v-if="viewsFailure" :error="viewsFailure" @retry="view.reload" />
    <p v-if="!isReady && !viewsFailure" role="status" class="text-muted-foreground">
      {{ viewTexts.loading }}
    </p>
    <template v-if="isReady">
      <MyWorkGroups v-if="myWork" :view="view" :counts="myWork.counts.value" />
      <div class="flex min-h-[41px] flex-wrap items-center justify-between gap-2 border-b pb-1">
        <div class="flex flex-wrap items-center gap-2">
          <div role="group" :aria-label="viewTexts.layout" class="flex flex-wrap gap-0.5">
            <button
              v-for="offered in offeredLayouts"
              :key="offered"
              type="button"
              class="inline-flex h-6 touch-target items-center gap-1 rounded-sm border border-transparent px-[5px] text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground aria-pressed:border-foreground aria-pressed:text-foreground"
              :aria-pressed="layout === offered"
              @click="edit({ layout: offered })"
            >
              <component :is="LAYOUT_ICONS[offered]" class="size-4" aria-hidden="true" />{{
                viewTexts.layouts[offered]
              }}
            </button>
          </div>
          <SearchForm
            v-model="search"
            compact
            :label="messages.list.search.label"
            :submit="messages.list.search.submit"
          />
        </div>
        <ChoiceGroup
          v-model="show"
          compact
          :name="messages.list.filter"
          :options="messages.list.filters"
        />
      </div>
      <WorkItemViewNotice
        :view="view"
        :broken-parts="brokenParts"
        @ask="askAboutView"
        @focus-tab="tabs?.focusOpenTab()"
      />
      <WorkItemQueryControls
        :key="open?.id"
        v-model:expression="expression"
        v-model:sorts="sorts"
        v-model:group-by="groupBy"
        v-model:properties="properties"
        v-model:links="links"
        :workspace-id="workspace.id"
        :place="place"
        :problems="problems"
        :layout="layout"
        :broken-properties="brokenProperties"
        :broken-links="brokenLinks"
      >
        <WorkItemExportDialog
          v-if="hasWorkspacePermission('work_item.export') && !isFilterUnreadable && !problems"
          :workspace-id="workspace.id"
          :query="query"
        />
      </WorkItemQueryControls>
      <WorkItemFilterUnreadable v-if="isFilterUnreadable" @drop="expression = undefined" />
      <WorkItemBulkActions
        :workspace="workspace"
        :place="place"
        :selection="selection"
        :selectable="selectable"
        :rights="rights"
        :open-item="openFrame?.openItem"
        :has-unsaved-input="openFrame?.hasUnsavedEdits ?? false"
        @changed="showBulkChange"
      />
      <WorkItemLabelLoader
        v-if="properties?.includes('labels')"
        v-model="labels"
        :workspace-id="workspace.id"
        :place="place"
      />
      <WorkItemCustomValueLoader
        v-if="shownCustomFields.length > 0"
        v-model="describeCustomValue"
        :workspace-id="workspace.id"
        :fields="shownCustomFields"
        :items="items"
      />
      <p role="status" class="text-sm wrap-anywhere empty:sr-only">
        <template v-if="goneKey">{{ liveTexts.gone(goneKey) }}</template>
      </p>
      <component
        :is="WORK_ITEM_LAYOUTS[layout]"
        ref="layoutControl"
        :workspace-id="workspace.id"
        :place="place"
        :name="name"
        :query="query"
        :group-by="groupBy"
        :properties="properties"
        :is-refused="problems !== undefined"
        @shown="places = $event"
        @failed="failure = $event"
        @refused="refusedFields = $event"
      >
        <template #failure>
          <WorkItemQueryRefusal>{{ refusedText }}</WorkItemQueryRefusal>
        </template>
        <template #empty>
          <p role="status" class="text-muted-foreground">{{ emptyText }}</p>
          <!-- Somebody who looks for a key may not know that it is archived. -->
          <Button
            v-if="search && show === 'active'"
            type="button"
            variant="outline"
            class="touch-target"
            @click="show = 'archived'"
          >
            {{ messages.list.searchArchived }}
          </Button>
        </template>
      </component>
    </template>
    <WorkItemFrame
      v-if="openKey && navigation.presentation"
      ref="openFrame"
      :workspace="workspace"
      :item-key="openKey"
      :presentation="navigation.presentation"
      :navigation="navigation"
      @changed="showChanged"
      @gone="layoutControl?.forgetItem($event)"
    />
    <LeaveConfirmation :is-edited="hasUnsavedEdits" :detail="moveTexts.unsavedChoices" />
  </div>
</template>
