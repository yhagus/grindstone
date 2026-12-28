<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";
import type { WorkItemLayoutProps, WorkItemPlace } from "~/utils/workItemLayouts";

/**
 * Loads the work items of a layout with `useWorkItemPages()` and names their groups. The default slot draws
 * them. Without a field to group by, it gets one group without a name. Key this by `groupBy`. `expected` are
 * the values that have a group even without work items, in their order. No value comes last then. The keyboard
 * skips what is in `closedGroups`.
 */
const props = defineProps<
  WorkItemLayoutProps & {
    expected?: readonly string[];
    closedGroups?: ReadonlySet<string>;
  }
>();
const emit = defineEmits<{
  shown: [places: readonly WorkItemPlace[]];
  failed: [error: unknown];
  refused: [fields: readonly string[]];
}>();
defineSlots<{
  default(props: {
    groups: readonly WorkItemGroup[];
    loadMore: (groupValue: string) => Promise<void>;
    checkNow: () => Promise<void>;
  }): unknown;
  failure(): unknown;
  empty(): unknown;
}>();

const messages = useMessages(workItemViewMessages);
const { groupBy, workspaceId, place } = props;
const { noticeGone } = useWorkItemContext();
const pages = useWorkItemPages(workspaceId, {
  readQuery: () => props.query,
  readGroupBy: () => groupBy,
  readFields: () => props.properties?.filter((key) => !isListedProperty(key)) ?? [],
  onHeldGone: noticeGone,
});
const { parts, total, failure, refusedFields } = pages;
watch(failure, (current) => emit("failed", current));
watch(refusedFields, (fields) => emit("refused", fields));

const ordered = computed((): readonly WorkItemPart[] => {
  const found = parts.value ?? [];
  if (!props.expected) return found;
  const values = new Set([...props.expected, ...found.map(({ value }) => value)]);
  const named = [...values].filter((value) => value !== "");
  return [...named, ...(values.has("") ? [""] : [])].map(
    (value): WorkItemPart =>
      found.find((part) => part.value === value) ?? {
        value,
        count: 0,
        items: [],
        hasMore: false,
        isLoading: false,
        failure: undefined,
      },
  );
});
const describeGroup = groupBy
  ? useGroupNames(workspaceId, place, groupBy, () => ordered.value.map(({ value }) => value))
  : () => ({ name: "" });
const groups = computed(() =>
  ordered.value.map((part) => ({ ...part, ...describeGroup(part.value, part.items ?? []) })),
);

const places = computed(() =>
  ordered.value.flatMap(({ value, items = [] }) =>
    props.closedGroups?.has(value)
      ? []
      : items.map((item): WorkItemPlace => ({ key: toPlaceKey(value, item.id), item })),
  ),
);
watch(places, (current) => emit("shown", current), { immediate: true });

/** The group that goes on after the place, as long as that is its last one. */
function findPartToExtend(placeKey: string): WorkItemPart | undefined {
  return ordered.value.find(({ value, items, hasMore }) => {
    const last = items?.at(-1);
    return hasMore && last && toPlaceKey(value, last.id) === placeKey;
  });
}

const { checkAgain, replaceItem, forgetItem, holdPlace } = pages;
defineExpose({
  checkAgain,
  showFirstPage: checkAgain,
  replaceItem,
  forgetItem,
  holdPlace,
  hasMoreAfter: (placeKey: string) => findPartToExtend(placeKey) !== undefined,
  async loadMoreAfter(placeKey: string) {
    const part = findPartToExtend(placeKey);
    if (part) await pages.loadMore(part.value);
  },
});
</script>

<template>
  <template v-if="failure">
    <slot v-if="isRefused" name="failure" />
    <LoadFailure v-else :error="failure" @retry="pages.retry" />
  </template>
  <div v-else-if="parts" class="space-y-4">
    <WorkItemTotal :total="total" />
    <slot v-if="total === 0" name="empty" />
    <slot :groups="groups" :load-more="pages.loadMore" :check-now="pages.checkNow" />
  </div>
  <p v-else role="status" class="text-muted-foreground">{{ messages.groupBy.loading }}</p>
</template>
