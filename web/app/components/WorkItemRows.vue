<script setup lang="ts">
import { ChevronDown, ChevronRight } from "@lucide/vue";
import { useWindowVirtualizer } from "@tanstack/vue-virtual";
import { useEventListener, useResizeObserver } from "@vueuse/core";

import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The rows of the List, one group below the other, below `<WorkItemGroups>`. Only those near the screen are
 * on the page, and the one that the user is at. The rest of a group loads when its end comes near the screen.
 */
const props = defineProps<{
  groups: readonly WorkItemGroup[];
  /** Without groups, there is one without a heading. */
  isGrouped: boolean;
  properties: readonly string[];
  closedGroups: ReadonlySet<string>;
  /** The place that stays on the page wherever the user scrolls. */
  heldPlace: string | undefined;
}>();
const emit = defineEmits<{ toggle: [groupValue: string]; more: [groupValue: string] }>();

/** Something that has a height of its own in the list. */
type Entry = { key: string; group: WorkItemGroup } & (
  | { kind: "heading" | "columns" | "end" }
  | { kind: "row"; item: WorkItem; position: number }
);

/** How high an entry probably is before it is on the page. A row without room for columns is higher. */
const ENTRY_HEIGHTS = { heading: 40, columns: 28, row: 37, end: 40 };
const COMPACT_ROW_HEIGHT = 100;
/** How many entries beside the screen are on the page. */
const OVERSCAN = 10;

/** The least widths of the columns, in pixels. Without room for all of them, no row has columns. */
const CHOICE_WIDTH = 20;
const TITLE_WIDTH = 176;
const STATUS_WIDTH = 112;
const PROPERTY_WIDTH = 84;
const COLUMN_GAP = 8;

const messages = useMessages(workItemViewMessages);
const itemTexts = useMessages(workItemMessages);
const { nameProperty } = useWorkItemContext();
const id = useId();
const frame = useTemplateRef("frame");

const width = ref(0);
/** Where the list starts on the page. It moves with everything above it. */
const listTop = ref(0);
function measureList(): void {
  if (!frame.value) return;
  const { top, width: current } = frame.value.getBoundingClientRect();
  listTop.value = Math.round(top + window.scrollY);
  width.value = current;
}
onMounted(measureList);
useResizeObserver([frame, document.body], measureList);

const leastWidth = computed(() =>
  props.properties.reduce(
    (sum, key) => sum + COLUMN_GAP + (key === "status" ? STATUS_WIDTH : PROPERTY_WIDTH),
    CHOICE_WIDTH + COLUMN_GAP + TITLE_WIDTH,
  ),
);
const isCompact = computed(() => width.value < leastWidth.value);
const columns = computed(() => {
  const widths = props.properties.map((key) =>
    key === "status" ? `minmax(${STATUS_WIDTH}px, 1fr)` : `minmax(${PROPERTY_WIDTH}px, 1fr)`,
  );
  return {
    gridTemplateColumns: `${CHOICE_WIDTH}px minmax(${TITLE_WIDTH}px, 3fr) ${widths.join(" ")}`,
  };
});

const entries = computed(() =>
  props.groups.flatMap((group): Entry[] => {
    const start = `${group.value}/`;
    const heading: Entry[] = props.isGrouped
      ? [{ key: `heading:${start}`, kind: "heading", group }]
      : [];
    if (props.closedGroups.has(group.value) || group.count + (group.items?.length ?? 0) === 0) {
      return heading;
    }
    const rows = (group.items ?? []).map((item, position): Entry => ({
      key: toPlaceKey(group.value, item.id),
      kind: "row",
      group,
      item,
      position,
    }));
    return [
      ...heading,
      ...(isCompact.value ? [] : [{ key: `columns:${start}`, kind: "columns", group } as const]),
      ...rows,
      ...(group.hasMore ? [{ key: `end:${start}`, kind: "end", group } as const] : []),
    ];
  }),
);
/** Screen readers need the headings, and those of the columns, wherever the user is. */
const fixedIndexes = computed(() =>
  entries.value.flatMap(({ kind }, index) =>
    kind === "heading" || kind === "columns" ? index : [],
  ),
);

/** The place that the keyboard goes to, which is not on the page yet. */
const revealedPlace = ref<string>();
const keptIndexes = computed(() => {
  const kept = [props.heldPlace, revealedPlace.value];
  return entries.value.flatMap(({ key }, index) => (kept.includes(key) ? index : []));
});

const virtualizer = useWindowVirtualizer<HTMLElement>(
  computed(() => {
    const { value: all } = entries;
    const rowHeight = isCompact.value ? COMPACT_ROW_HEIGHT : ENTRY_HEIGHTS.row;
    const alwaysThere = [...fixedIndexes.value, ...keptIndexes.value];
    return {
      count: all.length,
      getItemKey: (index: number) => all[index]?.key ?? index,
      estimateSize: (index: number) => {
        const kind = all[index]?.kind ?? "row";
        return kind === "row" ? rowHeight : ENTRY_HEIGHTS[kind];
      },
      overscan: OVERSCAN,
      scrollMargin: listTop.value,
      rangeExtractor: ({ startIndex, endIndex, overscan, count }) => {
        const first = Math.max(0, startIndex - overscan);
        const last = Math.min(count - 1, endIndex + overscan);
        const near = Array.from({ length: Math.max(0, last - first + 1) }, (_, at) => first + at);
        return [...new Set([...near, ...alwaysThere])].toSorted((one, other) => one - other);
      },
    };
  }),
);
function measure(element: unknown): void {
  const root = element && typeof element === "object" && "$el" in element ? element.$el : element;
  if (root === null || root instanceof HTMLElement) virtualizer.value.measureElement(root);
}

/** The groups with what of them is on the page, and where. */
const sections = computed(() => {
  const shown = virtualizer.value.getVirtualItems();
  const { measurementsCache: measured } = virtualizer.value;
  let nextIndex = 0;
  return props.groups.flatMap((group) => {
    const firstIndex = nextIndex;
    while (entries.value[nextIndex]?.group.value === group.value) nextIndex += 1;
    const top = measured[firstIndex]?.start;
    const bottom = measured[nextIndex - 1]?.end;
    if (top === undefined || bottom === undefined) return [];
    const own = shown.flatMap(({ index, start }) => {
      const entry = entries.value[index];
      if (!entry || index < firstIndex || index >= nextIndex) return [];
      return { ...entry, index, place: { top: `${start - top}px` } };
    });
    return {
      group,
      isOpen: !props.closedGroups.has(group.value),
      place: { top: `${top - listTop.value}px`, height: `${bottom - top}px` },
      heading: own.find(({ kind }) => kind === "heading"),
      columns: own.find(({ kind }) => kind === "columns"),
      rows: own.flatMap((entry) => (entry.kind === "row" ? entry : [])),
      end: own.find(({ kind }) => kind === "end"),
    };
  });
});

watch(
  () =>
    sections.value.flatMap(({ group, end }) =>
      end && !group.isLoading && !group.failure ? group.value : [],
    ),
  (reached) => reached.forEach((value) => emit("more", value)),
);

/**
 * What was in sight at the last scroll, with how far from the top of the screen: the held place first, then
 * the others from top to bottom. Empty while the list starts below that, so that nothing has to stay.
 */
let view: readonly { key: string; top: number }[] = [];
let viewedFrom = 0;

function rememberView(): void {
  viewedFrom = window.scrollY;
  const { measurementsCache: measured } = virtualizer.value;
  const inSight = measured.flatMap(({ index, start, end }) => {
    const key = entries.value[index]?.key;
    const isInSight = end > viewedFrom && start < viewedFrom + window.innerHeight;
    return key && isInSight ? { key, top: start - viewedFrom } : [];
  });
  const held = inSight.filter(({ key }) => key === props.heldPlace);
  view = viewedFrom > listTop.value ? [...held, ...inSight] : [];
}
// Before the virtualizer hears of it and shows other rows.
useEventListener(window, "scroll", rememberView, { capture: true, passive: true });

/** Scrolls as far as what was in sight has moved since. */
function returnToView(): void {
  const isAtEnd = window.scrollY + window.innerHeight >= document.documentElement.scrollHeight - 1;
  // Something else scrolled, such as the focus. At the end, the list can only have become shorter.
  if (window.scrollY !== viewedFrom && !isAtEnd) return rememberView();
  const indexes = new Map(entries.value.map(({ key }, index) => [key, index]));
  const anchor = view.find(({ key }) => indexes.has(key));
  const index = anchor && indexes.get(anchor.key);
  if (!anchor || index === undefined) return;
  const top = (virtualizer.value.measurementsCache[index]?.start ?? 0) - anchor.top;
  if (Math.abs(top - window.scrollY) < 1) return;
  window.scrollTo({ top, behavior: "instant" });
  viewedFrom = window.scrollY;
}

// Rows that come, go or get another height above the screen leave what is on it where it is.
virtualizer.value.shouldAdjustScrollPositionOnItemSizeChange = () => false;
watch(sections, returnToView, { flush: "post" });
watch(() => props.heldPlace, rememberView);

// Every row has another height with columns than without.
watch(isCompact, () => virtualizer.value.measure());

// The browser takes the focus from a row that gets another place among the others.
watch(entries, async () => {
  const { activeElement } = document;
  if (!(activeElement instanceof HTMLElement) || !frame.value?.contains(activeElement)) return;
  await nextTick();
  if (activeElement.isConnected && document.activeElement === document.body) {
    activeElement.focus({ preventScroll: true });
  }
});

defineExpose({
  /** Puts the place on the page and scrolls to it, unless it is in sight. */
  async reveal(placeKey: string) {
    revealedPlace.value = placeKey;
    // The list has another width right after a panel beside it is gone.
    measureList();
    await nextTick();
    frame.value
      ?.querySelector(`[data-place="${CSS.escape(placeKey)}"]`)
      ?.scrollIntoView({ block: "nearest", behavior: "instant" });
    rememberView();
  },
});
</script>

<template>
  <!-- The rows keep their place themselves when something above them changes. -->
  <div
    ref="frame"
    class="relative [overflow-anchor:none]"
    :style="{ height: `${virtualizer.getTotalSize()}px` }"
  >
    <component
      :is="isGrouped ? 'section' : 'div'"
      v-for="{ group, isOpen, place, heading, columns: head, rows, end } in sections"
      :key="group.value"
      :aria-labelledby="isGrouped ? `${id}-${group.value}` : undefined"
      class="absolute inset-x-0"
      :style="place"
    >
      <h3 v-if="heading" :ref="measure" :data-index="heading.index" class="pt-3 pb-1">
        <button
          type="button"
          class="flex touch-target min-h-6 max-w-full items-center gap-2 rounded-md pr-2 text-left text-xs font-medium hover:bg-accent"
          :aria-expanded="isOpen"
          @click="emit('toggle', group.value)"
        >
          <component
            :is="isOpen ? ChevronDown : ChevronRight"
            class="size-4 shrink-0 text-muted-foreground"
            aria-hidden="true"
          />
          <WorkItemGroupName :id="`${id}-${group.value}`" :group="group" />
          <WorkItemGroupCount :count="group.count" />
        </button>
      </h3>
      <div
        v-if="rows.length > 0"
        role="table"
        :aria-labelledby="isGrouped ? `${id}-${group.value}` : undefined"
        :aria-label="isGrouped ? undefined : itemTexts.list.title"
        :aria-rowcount="Math.max(group.count, group.items?.length ?? 0) + (head ? 1 : 0)"
      >
        <div
          v-if="head"
          :ref="measure"
          role="row"
          aria-rowindex="1"
          :data-index="head.index"
          class="absolute inset-x-0 grid min-h-7 items-center gap-x-2 border-b pr-2 pl-1 text-xs font-medium text-muted-foreground"
          :style="[head.place, columns]"
        >
          <span role="columnheader"><span class="sr-only">{{ messages.rows.choice }}</span></span>
          <span role="columnheader">{{ messages.rows.item }}</span>
          <span
            v-for="property in properties"
            :key="property"
            role="columnheader"
            class="truncate"
            :title="nameProperty(property)"
            >{{ nameProperty(property) }}</span
          >
        </div>
        <WorkItemListRow
          v-for="row in rows"
          :key="row.key"
          :ref="measure"
          :data-index="row.index"
          :aria-rowindex="row.position + (head ? 2 : 1)"
          :item="row.item"
          :place-key="row.key"
          :properties="properties"
          :is-compact="isCompact"
          class="absolute inset-x-0"
          :style="[row.place, isCompact ? undefined : columns]"
        />
      </div>
      <div
        v-if="end"
        :ref="measure"
        :data-index="end.index"
        class="absolute inset-x-0 py-2"
        :style="end.place"
      >
        <LoadFailure
          v-if="group.failure"
          :error="group.failure"
          @retry="emit('more', group.value)"
        />
        <p v-else role="status" class="text-xs text-muted-foreground">
          {{ messages.rows.loading }}
        </p>
      </div>
    </component>
  </div>
</template>
