<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";
import type { WorkItemQuery } from "~/utils/workItemLayouts";

/**
 * Work items for `<PlannedItems>`, those of a plan or those that it can still get, and more of them with a button.
 * `fixed` is the condition that says which. They follow the live connection, see `useWorkItemPages()`.
 */
const props = defineProps<{
  workspaceId: string;
  query: WorkItemQuery;
  fixed: WorkItemCondition;
  /** What to say without any. */
  empty: string;
  isTotalShown: boolean;
}>();
const emit = defineEmits<{
  /** All that are loaded, whenever they are others or in another state. */
  shown: [items: readonly WorkItem[]];
  /** What the API refused in the filter and the order, for `<WorkItemQueryControls>`. */
  refused: [problems: QueryProblems | undefined];
}>();
defineSlots<{ default(props: { items: readonly WorkItem[] }): unknown }>();

const messages = useMessages(workItemViewMessages);
const { workspaceId, fixed } = props;
const pages = useWorkItemPages(workspaceId, {
  readQuery: () => props.query,
  readGroupBy: () => "",
  readFields: () => [],
  // No place is held here.
  onHeldGone: () => undefined,
  fixed,
});
const { parts, total, failure } = pages;

const loaded = computed(() => parts.value?.[0]);
const items = computed(() => loaded.value?.items ?? []);
watch(items, (current) => emit("shown", current), { immediate: true });
const problems = computed(() => {
  const found = readQueryProblems(failure.value);
  return found && readProblemsBeside(found);
});
watch(problems, (current) => emit("refused", current));

const hasMore = computed(() => loaded.value?.hasMore ?? false);
async function loadMore(): Promise<void> {
  await pages.loadMore("");
}

defineExpose({
  hasMore,
  loadMore,
  checkAgain: pages.checkAgain,
  /** Takes out work items that belong to the other list by now, before the API says so. */
  forgetItems: (itemIds: readonly string[]) => itemIds.forEach(pages.forgetItem),
});
</script>

<template>
  <template v-if="failure">
    <WorkItemQueryRefusal v-if="problems" />
    <LoadFailure v-else :error="failure" @retry="pages.retry" />
  </template>
  <div v-else-if="loaded" class="space-y-4">
    <WorkItemTotal v-if="isTotalShown" :total="total" />
    <p v-if="total === 0" role="status" class="text-muted-foreground">{{ empty }}</p>
    <slot :items="items" />
    <LoadFailure v-if="loaded.failure" :error="loaded.failure" @retry="loadMore" />
    <Button
      v-else-if="hasMore"
      type="button"
      variant="outline"
      class="touch-target aria-disabled:opacity-50"
      :aria-disabled="loaded.isLoading"
      @click="loadMore"
    >
      {{ loaded.isLoading ? messages.rows.loading : messages.rows.more }}
    </Button>
  </div>
  <p v-else role="status" class="text-muted-foreground">{{ messages.rows.loading }}</p>
</template>
