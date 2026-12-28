<script setup lang="ts">
import { useIntersectionObserver } from "@vueuse/core";

import { workItemViewMessages } from "~/messages/workItemViews";

/**
 * The work items of one group, below `<WorkItemGroups>`. When the API gave only their number, the first ones
 * load once the group comes into sight, and more when the user asks. The slot shows one of them. Classes go to
 * the list.
 */
defineOptions({ inheritAttrs: false });
const props = defineProps<{
  group: WorkItemGroup;
  loadMore: (groupValue: string) => Promise<void>;
  itemClass?: string;
}>();
defineSlots<{ default(props: { item: WorkItem; placeKey: string }): unknown }>();

/** How far below the screen a group already loads. */
const LOADING_MARGIN = "300px";
/** The least height of a work item, which holds the place of those that are not loaded. */
const ITEM_HEIGHT = 44;
/** For how many of them it holds the place at most. */
const MOST_HELD_PLACES = 20;

const messages = useMessages(workItemViewMessages);
const frame = useTemplateRef("frame");
const isWaiting = computed(() => !props.group.items && props.group.hasMore);

useIntersectionObserver(
  () => (isWaiting.value ? frame.value : undefined),
  ([entry]) => {
    if (entry?.isIntersecting) void props.loadMore(props.group.value);
  },
  { rootMargin: LOADING_MARGIN },
);

async function showMore(): Promise<void> {
  const shownCount = props.group.items?.length ?? 0;
  await props.loadMore(props.group.value);
  await nextTick();
  // The button is gone with the last part.
  const firstAdded = props.group.items?.[shownCount];
  if (!props.group.hasMore && firstAdded) focusItem(firstAdded.id);
}

function focusItem(itemId: string): void {
  frame.value?.querySelector<HTMLElement>(`[data-item-id="${itemId}"]`)?.focus();
}
</script>

<template>
  <div
    ref="frame"
    :style="
      isWaiting && !group.failure
        ? { minHeight: `${Math.min(group.count, MOST_HELD_PLACES) * ITEM_HEIGHT}px` }
        : undefined
    "
  >
    <p v-if="isWaiting && !group.failure" role="status" class="py-2 text-sm text-muted-foreground">
      {{ messages.groupBy.loading }}
    </p>
    <ul v-if="group.items" v-bind="$attrs" class="empty:hidden">
      <li v-for="item in group.items" :key="item.id" :class="itemClass">
        <slot :item="item" :place-key="toPlaceKey(group.value, item.id)" />
      </li>
    </ul>
    <LoadFailure v-if="group.failure" :error="group.failure" @retry="showMore" />
    <Button
      v-else-if="group.items && group.hasMore"
      type="button"
      variant="ghost"
      size="sm"
      class="my-1 touch-target max-w-full aria-disabled:opacity-50"
      :aria-disabled="group.isLoading"
      @click="showMore"
    >
      <span class="truncate">{{ messages.groupBy.more(group.name) }}</span>
    </Button>
  </div>
</template>
