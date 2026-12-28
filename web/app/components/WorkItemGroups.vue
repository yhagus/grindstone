<script setup lang="ts">
import { workItemViewMessages } from "~/messages/workItemViews";
import type { WorkItemLayoutProps } from "~/utils/workItemLayouts";

/**
 * Loads which groups the work items have, for a layout that shows them in groups. The default slot draws them,
 * each with a `<WorkItemGroupItems>`, which loads its own work items. Key this by `groupBy`. `statuses` are
 * those that have a group even without work items.
 */
const props = defineProps<WorkItemLayoutProps & { statuses?: readonly WorkflowStatus[] }>();
const emit = defineEmits<{ shown: [items: readonly WorkItem[]]; failed: [error: unknown] }>();
defineSlots<{
  default(props: { groups: readonly WorkItemGroup[] }): unknown;
  failure(): unknown;
  empty(): unknown;
}>();

const messages = useMessages(workItemViewMessages);
const queryWorkItems = useWorkItemQuery(props.workspaceId);
const { groupBy, workspaceId, place } = props;
const name = `${props.name}:groups:${groupBy}`;

const { data, error, refresh } = useAsyncData(
  name,
  // The groups come with any part of the work items.
  () => queryWorkItems({ ...props.query, groupBy, limit: 1 }),
  { deep: false, watch: [() => props.query] },
);
watch(error, (current) => emit("failed", current?.cause));

/** The work items on the screen, by the value of their group. */
const itemsOf = shallowReactive(new Map<string, readonly WorkItem[]>());
const checks = ref(0);
provideWorkItemGroups({
  workspaceId,
  name,
  groupBy,
  query: toRef(props, "query"),
  checks,
  report: (value, items) => itemsOf.set(value, items),
});

const counted = computed(() => {
  const found = data.value?.groups ?? [];
  const values = new Set(props.statuses?.map(({ id }) => id));
  const ordered = [...values].map((value) => ({
    value,
    count: found.find((group) => group.value === value)?.count ?? 0,
  }));
  return [...ordered, ...found.filter(({ value }) => !values.has(value))];
});
const describeGroup = useGroupNames(workspaceId, place, groupBy, () =>
  counted.value.map(({ value }) => value),
);
const groups = computed(() =>
  counted.value.map((group) => ({
    ...group,
    ...describeGroup(group.value, itemsOf.get(group.value) ?? []),
  })),
);

const shown = computed(() => {
  // A work item with several values is in several groups.
  const items = groups.value.flatMap(({ value }) => itemsOf.get(value) ?? []);
  return [...new Map(items.map((item) => [item.id, item])).values()];
});
watch(shown, (items) => emit("shown", items), { immediate: true });

let lastCheck = 0;

/** What is there stays when the API cannot say what is there now. */
async function checkAgain(): Promise<void> {
  if (error.value) return refresh();
  const check = ++lastCheck;
  const asked = props.query;
  checks.value += 1;
  try {
    const current = await queryWorkItems({ ...asked, groupBy, limit: 1 });
    // Something else may have loaded newer groups.
    if (check === lastCheck && props.query === asked) data.value = current;
  } catch {
    // The next check asks again.
  }
}
onScopeDispose(onTabReturn(() => void checkAgain()));

defineExpose({ checkAgain, showFirstPage: checkAgain });
</script>

<template>
  <template v-if="error">
    <slot v-if="isRefused" name="failure" />
    <LoadFailure v-else :error="error.cause" @retry="refresh" />
  </template>
  <div v-else-if="data" class="space-y-4">
    <WorkItemTotal :total="data.total" />
    <slot v-if="data.total === 0" name="empty" />
    <slot :groups="groups" />
  </div>
  <p v-else role="status" class="text-muted-foreground">{{ messages.groupBy.loading }}</p>
</template>
