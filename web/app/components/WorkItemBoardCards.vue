<script setup lang="ts">
import { useVirtualizer } from "@tanstack/vue-virtual";
import { useIntersectionObserver } from "@vueuse/core";

import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The cards of one column, which scrolls by itself. Of a long column, only the cards near the part in sight are
 * on the page, and those in `keptIds`. When the API gave only their number, the first ones load once the column
 * comes into sight, and more when the user asks. The slot shows one of them.
 */
defineOptions({ inheritAttrs: false });
const props = defineProps<{
  group: WorkItemGroup;
  keptIds: readonly string[];
  loadMore: (groupValue: string) => Promise<void>;
}>();
/** The button that loaded the last cards is gone, and the first of them takes the focus. */
const emit = defineEmits<{ added: [itemId: string] }>();
defineSlots<{ default(props: { item: WorkItem; placeKey: string }): unknown }>();

/** How far beside the screen a column already loads. */
const LOADING_MARGIN = "300px";
/** How high a card probably is before it is on the page. */
const CARD_HEIGHT = 96;
const CARD_GAP = 8;
/** For how many cards a column holds the place at most before they are loaded. */
const MOST_HELD_PLACES = 20;
/** A column with no more cards than this has all of them on the page. */
const MOST_WHOLE = 50;
/** How many cards beside the part in sight are on the page in a longer one. */
const OVERSCAN = 6;

const messages = useMessages(workItemViewMessages);
const frame = useTemplateRef("frame");
const items = computed(() => props.group.items ?? []);
const isWaiting = computed(() => !props.group.items && props.group.hasMore);

useIntersectionObserver(
  () => (isWaiting.value ? frame.value : undefined),
  ([entry]) => {
    if (entry?.isIntersecting) void props.loadMore(props.group.value);
  },
  { rootMargin: LOADING_MARGIN },
);

const virtualizer = useVirtualizer<HTMLElement, HTMLElement>(
  computed(() => {
    const { value: all } = items;
    const kept = all.flatMap(({ id }, index) => (props.keptIds.includes(id) ? index : []));
    return {
      count: all.length,
      getScrollElement: () => frame.value,
      getItemKey: (index: number) => all[index]?.id ?? index,
      estimateSize: () => CARD_HEIGHT,
      gap: CARD_GAP,
      overscan: all.length <= MOST_WHOLE ? MOST_WHOLE : OVERSCAN,
      initialRect: { width: 0, height: CARD_HEIGHT },
      rangeExtractor: (range: ShownRange) => listShownIndexes(range, kept),
    };
  }),
);
const cards = computed(() =>
  virtualizer.value.getVirtualItems().flatMap(({ index, start }) => {
    const item = items.value[index];
    return item ? { item, index, start } : [];
  }),
);
function measure(element: unknown): void {
  if (element === null || element instanceof HTMLElement) virtualizer.value.measureElement(element);
}

function readStarts(): Map<string, number> {
  const { measurementsCache: measured } = virtualizer.value;
  return new Map(measured.flatMap(({ index, start }) => [[items.value[index]?.id ?? "", start]]));
}
let starts = new Map<string, number>();
/** Cards that come or go above the part in sight leave it where it is. */
watch(
  items,
  async () => {
    const before = starts;
    await nextTick();
    starts = readStarts();
    const { value: element } = frame;
    if (!element || element.scrollTop === 0) return;
    const { scrollTop } = element;
    const anchor = [...before].find(([id, start]) => start >= scrollTop && starts.has(id));
    if (!anchor) return;
    const [id, start] = anchor;
    element.scrollTop = scrollTop + (starts.get(id) ?? start) - start;
  },
  { flush: "pre" },
);
function rememberStarts(): void {
  starts = readStarts();
}

async function showMore(): Promise<void> {
  const shownCount = items.value.length;
  await props.loadMore(props.group.value);
  await nextTick();
  const firstAdded = items.value[shownCount];
  if (!props.group.hasMore && firstAdded) emit("added", firstAdded.id);
}
</script>

<template>
  <div
    ref="frame"
    data-column-cards
    class="min-h-0 overflow-y-auto overscroll-y-contain px-2 pt-0.5 pb-2 [overflow-anchor:none]"
    :style="
      isWaiting && !group.failure
        ? { minHeight: `${Math.min(group.count, MOST_HELD_PLACES) * CARD_HEIGHT}px` }
        : undefined
    "
    @scroll.passive="rememberStarts"
  >
    <p v-if="isWaiting && !group.failure" role="status" class="py-2 text-sm text-muted-foreground">
      {{ messages.groupBy.loading }}
    </p>
    <ul
      v-if="items.length > 0"
      class="relative"
      :style="{ height: `${virtualizer.getTotalSize()}px` }"
    >
      <li
        v-for="{ item, index, start } in cards"
        :key="item.id"
        :ref="measure"
        :data-index="index"
        :aria-setsize="Math.max(group.count, items.length)"
        :aria-posinset="index + 1"
        v-bind="$attrs"
        class="absolute inset-x-0"
        :style="{ top: `${start}px` }"
      >
        <slot :item="item" :place-key="toPlaceKey(group.value, item.id)" />
      </li>
    </ul>
    <LoadFailure v-if="group.failure" :error="group.failure" @retry="showMore" />
    <Button
      v-else-if="group.items && group.hasMore"
      type="button"
      variant="ghost"
      size="sm"
      class="mt-1 touch-target max-w-full aria-disabled:opacity-50"
      :aria-disabled="group.isLoading"
      @click="showMore"
    >
      <span class="truncate">{{ messages.groupBy.more(group.name) }}</span>
    </Button>
  </div>
</template>
