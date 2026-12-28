<script setup lang="ts">
import { useIntersectionObserver } from "@vueuse/core";

import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The work items of one group, below `<WorkItemGroups>`. They load once the group comes into sight, and more of
 * them when the user asks. The slot shows one of them. Classes go to the list.
 */
defineOptions({ inheritAttrs: false });
const props = defineProps<{ group: WorkItemGroup; itemClass?: string }>();
defineSlots<{ default(props: { item: WorkItem }): unknown }>();

const PAGE_SIZE = 20;
/** The most that one request can give. */
const MOST_AT_ONCE = 100;
/** How far below the screen a group already loads. */
const LOADING_MARGIN = "300px";
/** The least height of a work item, which holds the place of those that are not loaded. */
const ITEM_HEIGHT = 44;

const messages = useMessages(workItemViewMessages);
const { workspaceId, name, groupBy, query, checks, report } = useWorkItemGroupLoader();
const queryWorkItems = useWorkItemQuery(workspaceId);
const frame = useTemplateRef("frame");
const wasSeen = ref(false);
const isLoadingMore = ref(false);
const moreFailure = shallowRef<unknown>();

function load(part: { cursor?: string; limit: number }) {
  return queryWorkItems({ ...query.value, groupBy, group: props.group.value, ...part });
}

const { data, error, refresh } = useAsyncData(
  `${name}:${props.group.value}`,
  () => load({ limit: PAGE_SIZE }),
  { deep: false, immediate: false },
);
const items = computed(() => data.value?.items);
watch(items, (current) => report(props.group.value, current ?? []), { immediate: true });
onBeforeUnmount(() => report(props.group.value, []));

const { stop } = useIntersectionObserver(
  frame,
  ([entry]) => {
    if (!entry?.isIntersecting) return;
    wasSeen.value = true;
    stop();
    void refresh();
  },
  { rootMargin: LOADING_MARGIN },
);

watch(query, () => {
  if (wasSeen.value) void refresh();
});

watch(checks, async () => {
  if (!wasSeen.value) return;
  if (error.value) return refresh();
  const { value: shown } = data;
  const limit = Math.min(MOST_AT_ONCE, Math.max(PAGE_SIZE, shown?.items.length ?? 0));
  try {
    const current = await load({ limit });
    // Something else may have loaded newer ones.
    if (data.value === shown) data.value = current;
  } catch {
    // The next check asks again.
  }
});

async function showMore(): Promise<void> {
  const { value: shown } = data;
  if (!shown?.nextCursor || isLoadingMore.value) return;
  isLoadingMore.value = true;
  moreFailure.value = undefined;
  try {
    const more = await load({ cursor: shown.nextCursor, limit: PAGE_SIZE });
    if (data.value !== shown) return;
    const known = new Set(shown.items.map(({ id }) => id));
    const added = more.items.filter(({ id }) => !known.has(id));
    data.value = { ...more, items: [...shown.items, ...added] };
    await nextTick();
    // The button is gone with the last part.
    if (!more.nextCursor) focusItem(added[0]?.id);
  } catch (failure) {
    moreFailure.value = failure;
  } finally {
    isLoadingMore.value = false;
  }
}

function focusItem(itemId: string | undefined): void {
  frame.value?.querySelector<HTMLElement>(`[data-item-id="${itemId}"]`)?.focus();
}
</script>

<template>
  <div
    ref="frame"
    :style="
      items || error
        ? undefined
        : { minHeight: `${Math.min(group.count, PAGE_SIZE) * ITEM_HEIGHT}px` }
    "
  >
    <LoadFailure v-if="error" :error="error.cause" @retry="refresh" />
    <p
      v-else-if="!items && group.count > 0"
      role="status"
      class="py-2 text-sm text-muted-foreground"
    >
      {{ messages.groupBy.loading }}
    </p>
    <ul v-else v-bind="$attrs" class="empty:hidden">
      <li v-for="item in items" :key="item.id" :class="itemClass"><slot :item="item" /></li>
    </ul>
    <LoadFailure v-if="moreFailure" :error="moreFailure" @retry="showMore" />
    <Button
      v-else-if="data?.nextCursor"
      type="button"
      variant="ghost"
      size="sm"
      class="my-1 touch-target max-w-full aria-disabled:opacity-50"
      :aria-disabled="isLoadingMore"
      @click="showMore"
    >
      <span class="truncate">{{ messages.groupBy.more(group.name) }}</span>
    </Button>
  </div>
</template>
