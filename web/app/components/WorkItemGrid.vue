<script setup lang="ts">
import { ChevronDown, ChevronRight } from "@lucide/vue";

import { navigationMessages } from "~/messages/navigation";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The work items of the Spreadsheet, below `<WorkItemGroups>`: one row for each and one column for each
 * property. It scrolls in both directions by itself, and only what is near the part in sight is on the page.
 * The rest of a group loads when its end comes near. The keyboard moves as in the ARIA grid pattern.
 */
const props = defineProps<{
  groups: readonly WorkItemGroup[];
  /** Without groups, there is one without a heading. */
  isGrouped: boolean;
  properties: readonly string[];
  closedGroups: ReadonlySet<string>;
  /** The place that stays on the page wherever the user scrolls. */
  heldPlace: string | undefined;
  loadMore: (groupValue: string) => Promise<void>;
}>();
const emit = defineEmits<{ toggle: [groupValue: string] }>();

const messages = useMessages(workItemViewMessages);
const itemTexts = useMessages(workItemMessages);
const orderTexts = useMessages(navigationMessages);
const { workspace, nameProperty, arrangeProperties } = useWorkItemContext();
const { fields } = useWorkItemQueryFields(workspace.value.id);
const id = useId();
const frame = useTemplateRef("frame");

/** What the columns show at once, while the address follows later. */
const properties = shallowRef(props.properties);
watch(
  () => props.properties,
  (current) => {
    properties.value = current;
  },
);
const columnKeys = computed(() => [CHOICE_COLUMN, TITLE_COLUMN, ...properties.value]);
const entries = computed(() => listGridEntries(props.groups, props.isGrouped, props.closedGroups));
const rowCount = computed(() => countGridRows(props.groups, props.isGrouped, props.closedGroups));

const { active, followFocus, handleKey, focusCell } = useWorkItemGridFocus(frame, {
  readEntries: () => entries.value,
  readColumns: () => columnKeys.value,
  reveal: (rowKey, column) => reveal(rowKey, column),
  countRowsInSight: () => countRowsInSight(),
  loadMore: (groupValue) => props.loadMore(groupValue),
  moveColumn,
});
const { shownEntries, shownColumns, sizes, countRowsInSight, reveal } = useWorkItemGridWindow(
  frame,
  {
    readEntries: () => entries.value,
    readProperties: () => properties.value,
    readKind: (property) =>
      fields.value?.find(({ key, custom }) => custom && key === property)?.kind,
    readKeptRows: () => [active.value.rowKey, props.heldPlace],
    readKeptColumn: () => active.value.column,
    readHeldRow: () => props.heldPlace,
  },
);

/** The groups with what of them is on the page. */
const sections = computed(() =>
  props.groups.flatMap((group) => {
    const own = shownEntries.value.filter((entry) => entry.group.value === group.value);
    return own.length > 0 ? { group, own } : [];
  }),
);

watch(
  () =>
    shownEntries.value.flatMap(({ kind, group }) =>
      kind === "end" && !group.isLoading && !group.failure ? group.value : [],
    ),
  (reached) => reached.forEach((value) => void props.loadMore(value)),
);

/** Read out after a column got another place. */
const announcement = ref("");

function arrange(arranged: string[], moved: string): void {
  if (isSameOrder(arranged, [...properties.value])) return;
  properties.value = arranged;
  arrangeProperties(arranged);
  const place = arranged.indexOf(moved) + 1;
  announcement.value = orderTexts.value.customize.moved(
    nameProperty(moved),
    place,
    arranged.length,
  );
}

function moveColumn(property: string, step: -1 | 1): void {
  if (!properties.value.includes(property)) return;
  const current = [...properties.value];
  arrange(moveAmong(current, current, property, step), property);
  void focusCell({ rowKey: HEADER_ROW, column: property });
}

function hideColumn(property: string): void {
  const index = properties.value.indexOf(property);
  const others = properties.value.filter((key) => key !== property);
  properties.value = others;
  arrangeProperties(others);
  void focusCell({
    rowKey: HEADER_ROW,
    column: others[Math.min(index, others.length - 1)] ?? TITLE_COLUMN,
  });
}

const { draggedId, mark, startDrag, handleTouchMove, handleContextMenu } = useTabDrag(
  frame,
  (property, place) => {
    const others = properties.value.filter((key) => key !== property);
    const index = others.indexOf(place.tabId) + (place.side === "after" ? 1 : 0);
    arrange(others.toSpliced(index, 0, property), property);
  },
);

defineExpose({
  /** Brings the place in sight, in the column where the user is. */
  async reveal(placeKey: string) {
    reveal(placeKey, active.value.column);
    await nextTick();
  },
  focusPlace: (placeKey: string) => focusCell({ rowKey: placeKey, column: active.value.column }),
});
</script>

<template>
  <div v-if="entries.length > 0">
    <p :id="`${id}-keys`" class="sr-only">{{ messages.grid.keys }}</p>
    <p role="status" class="sr-only">{{ announcement }}</p>
    <div
      ref="frame"
      role="grid"
      :aria-label="itemTexts.list.title"
      :aria-describedby="`${id}-keys`"
      aria-multiselectable="true"
      :aria-rowcount="rowCount"
      :aria-colcount="columnKeys.length"
      class="relative max-h-[max(20rem,calc(100dvh-var(--bar-height)-10rem))] overflow-auto overscroll-x-contain rounded-lg border [overflow-anchor:none]"
      @focusin="followFocus"
      @keydown="handleKey"
      @touchmove="handleTouchMove"
      @contextmenu="handleContextMenu"
    >
      <div role="rowgroup" class="sticky top-0 z-20" :style="{ width: `${sizes.width}px` }">
        <WorkItemGridHeader
          :columns="shownColumns"
          :properties="properties"
          :sizes="sizes"
          :active-column="active.rowKey === HEADER_ROW ? active.column : undefined"
          :dragged-property="draggedId"
          :mark="mark"
          @move="moveColumn"
          @hide="hideColumn"
          @press="startDrag"
        />
      </div>
      <div class="relative" :style="{ width: `${sizes.width}px`, height: `${sizes.height}px` }">
        <div
          v-for="{ group, own } in sections"
          :key="group.value"
          role="rowgroup"
          :aria-labelledby="isGrouped ? `${id}-${group.value}` : undefined"
        >
          <template v-for="entry in own" :key="entry.key">
            <WorkItemGridRow
              v-if="entry.kind === 'row'"
              :item="entry.item"
              :place-key="entry.key"
              :aria-rowindex="entry.rowNumber"
              :columns="shownColumns"
              :sizes="sizes"
              :active-column="active.rowKey === entry.key ? active.column : undefined"
              :style="{ top: `${entry.top}px` }"
            />
            <div
              v-else-if="entry.kind === 'heading'"
              role="row"
              :aria-rowindex="entry.rowNumber"
              :data-row="entry.key"
              class="absolute left-0 border-b bg-muted"
              :style="{
                top: `${entry.top}px`,
                width: `${sizes.width}px`,
                height: `${HEADING_HEIGHT}px`,
              }"
            >
              <div
                role="gridcell"
                aria-colindex="1"
                :aria-colspan="columnKeys.length"
                data-column=""
                class="sticky left-0 flex h-full items-center px-2"
                :style="{ width: `${sizes.visibleWidth}px` }"
              >
                <button
                  type="button"
                  class="flex touch-target min-h-6 max-w-full items-center gap-2 rounded-md pr-2 text-left text-xs font-medium hover:bg-accent"
                  :aria-expanded="!closedGroups.has(group.value)"
                  :tabindex="active.rowKey === entry.key ? 0 : -1"
                  @click="emit('toggle', group.value)"
                >
                  <component
                    :is="closedGroups.has(group.value) ? ChevronRight : ChevronDown"
                    class="size-4 shrink-0 text-muted-foreground"
                    aria-hidden="true"
                  />
                  <WorkItemGroupName :id="`${id}-${group.value}`" :group="group" />
                  <WorkItemGroupCount :count="group.count" />
                </button>
              </div>
            </div>
            <div
              v-else
              role="row"
              class="absolute left-0"
              :style="{ top: `${entry.top}px`, width: `${sizes.width}px` }"
            >
              <div
                role="gridcell"
                aria-colindex="1"
                :aria-colspan="columnKeys.length"
                class="sticky left-0 p-2"
                :style="{ width: `${sizes.visibleWidth}px` }"
              >
                <LoadFailure
                  v-if="group.failure"
                  :error="group.failure"
                  @retry="loadMore(group.value)"
                />
                <p v-else role="status" class="text-xs text-muted-foreground">
                  {{ messages.rows.loading }}
                </p>
              </div>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
